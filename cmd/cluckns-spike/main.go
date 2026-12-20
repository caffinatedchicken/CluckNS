// cluckns-spike is a throw-away preview of CluckNS (not a stage, not protection):
// a loopback DNS server that blocks names from a list and sends everything
// else encrypted over DoH. Standard library only. Fail-closed: if the DoH
// upstream does not answer, the client gets SERVFAIL – never plain DNS.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

var (
	listen    = flag.String("listen", "127.0.0.1:5454", "address to listen on (loopback only; 5353 is taken by Windows mDNS)")
	upstream  = flag.String("doh", "https://dns.quad9.net/dns-query", "DoH upstream URL")
	bootstrap = flag.String("ip", "9.9.9.9:443", "IP:port of the DoH server, so its own name is never looked up in plain DNS")
	lists     = flag.String("list", "", "comma-separated block list files (domains, hosts or ||domain^ format)")
	verbose   = flag.Bool("v", false, "show each query in this window (nothing is stored)")
)

var queries, blocked, failed atomic.Int64

func main() {
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		log.Fatal("refusing to listen on a non-loopback address in the preview: ", *listen)
	}
	bl := blockList{}
	for _, f := range strings.Split(*lists, ",") {
		if f = strings.TrimSpace(f); f == "" {
			continue
		}
		n, err := bl.load(f)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("list %s: %d names\n", f, n)
	}
	client := dohClient(*bootstrap)
	pc, err := net.ListenPacket("udp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("CluckNS preview listening on %s → %s (via %s), %d blocked names\n", *listen, *upstream, *bootstrap, len(bl))
	_, port, _ := net.SplitHostPort(*listen)
	fmt.Printf("Try:  nslookup -timeout=10 -port=%s dr.dk 127.0.0.1\n", port)
	go func() {
		for range time.Tick(30 * time.Second) {
			fmt.Printf("queries %d · blocked %d · upstream failures %d\n", queries.Load(), blocked.Load(), failed.Load())
		}
	}()
	buf := make([]byte, 4096)
	for {
		n, addr, err := pc.ReadFrom(buf)
		if err != nil {
			if *verbose {
				fmt.Println("read error:", err)
			}
			continue
		}
		if *verbose {
			fmt.Printf("packet %d bytes from %s\n", n, addr)
		}
		q := append([]byte(nil), buf[:n]...)
		go func() {
			if out := handle(client, bl, q); out != nil {
				pc.WriteTo(out, addr)
			}
		}()
	}
}

func handle(c *http.Client, bl blockList, q []byte) []byte {
	name, ok := qname(q)
	if !ok {
		if *verbose {
			fmt.Printf("not understood (% x …)\n", q[:min(len(q), 16)])
		}
		if len(q) < 12 {
			return nil // too short to answer at all
		}
		return reply(q, 1) // FORMERR instead of silence
	}
	queries.Add(1)
	if bl.blocks(name) {
		blocked.Add(1)
		if *verbose {
			fmt.Println("BLOCK", name)
		}
		return reply(q, 3) // NXDOMAIN
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := doh(ctx, c, *upstream, q)
	if err != nil {
		failed.Add(1)
		if *verbose {
			fmt.Println("FAIL ", name, err)
		}
		return reply(q, 2) // SERVFAIL – fail-closed, no plain fallback
	}
	if *verbose {
		fmt.Println("ok   ", name)
	}
	return out
}

// dohClient dials the DoH server by IP and verifies its certificate for the
// URL's host name – so no plain DNS lookup is ever needed.
func dohClient(ipPort string) *http.Client {
	d := &net.Dialer{Timeout: 5 * time.Second}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return d.DialContext(ctx, network, ipPort)
		},
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2: true,
		Proxy:             nil, // never a system proxy
	}
	return &http.Client{Transport: tr, Timeout: 6 * time.Second}
}

func doh(ctx context.Context, c *http.Client, url string, q []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(q))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("upstream HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 65535))
	if err != nil {
		return nil, err
	}
	if len(b) < 12 || b[0] != q[0] || b[1] != q[1] {
		return nil, errors.New("upstream answer does not match the query")
	}
	return b, nil
}

// qname reads the first question name (lower case, no trailing dot).
func qname(m []byte) (string, bool) {
	if len(m) < 12 || m[2]&0x80 != 0 || int(m[4])<<8|int(m[5]) != 1 {
		return "", false
	}
	var labels []string
	i := 12
	for {
		if i >= len(m) {
			return "", false
		}
		l := int(m[i])
		if l == 0 {
			break
		}
		if l > 63 || i+1+l > len(m) { // no compression in questions
			return "", false
		}
		labels = append(labels, strings.ToLower(string(m[i+1:i+1+l])))
		i += 1 + l
	}
	if i+5 > len(m) {
		return "", false
	}
	return strings.Join(labels, "."), true
}

// reply turns the query into an answer with the given RCODE and no records.
func reply(q []byte, rcode byte) []byte {
	name, _ := qname(q)
	end := 12 + len(name) + 2 + 4
	if name == "" {
		end = 12 + 1 + 4
	}
	if end > len(q) {
		end = len(q)
	}
	r := append([]byte(nil), q[:end]...)
	r[2] = 0x80 | (q[2] & 0x01) // QR=1, keep RD
	r[3] = 0x80 | rcode         // RA=1
	r[6], r[7], r[8], r[9], r[10], r[11] = 0, 0, 0, 0, 0, 0
	return r
}

type blockList map[string]bool

func (b blockList) blocks(name string) bool {
	for {
		if b[name] {
			return true
		}
		i := strings.IndexByte(name, '.')
		if i < 0 {
			return false
		}
		name = name[i+1:] // a listed domain also blocks its subdomains
	}
}

func (b blockList) load(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n := 0
	s := bufio.NewScanner(f)
	for s.Scan() {
		l := strings.TrimSpace(s.Text())
		if l == "" || l[0] == '#' || l[0] == '!' {
			continue
		}
		if f := strings.Fields(l); len(f) >= 2 && (f[0] == "0.0.0.0" || f[0] == "127.0.0.1") {
			l = f[1] // hosts format
		}
		l = strings.TrimSuffix(strings.TrimPrefix(l, "||"), "^")
		l = strings.TrimPrefix(l, "*.")
		l = strings.ToLower(strings.TrimSuffix(l, "."))
		if l == "" || l == "localhost" || strings.ContainsAny(l, " /$") {
			continue
		}
		if !b[l] {
			b[l] = true
			n++
		}
	}
	return n, s.Err()
}
