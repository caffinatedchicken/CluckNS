package main

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func query(name string) []byte {
	m := []byte{0x12, 0x34, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, l := range splitDots(name) {
		m = append(m, byte(len(l)))
		m = append(m, l...)
	}
	return append(m, 0, 0, 1, 0, 1)
}

func splitDots(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '.' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}

func TestQnameAndReply(t *testing.T) {
	q := query("Ads.Example.COM")
	n, ok := qname(q)
	if !ok || n != "ads.example.com" {
		t.Fatal(n, ok)
	}
	r := reply(q, 3)
	if r[0] != 0x12 || r[2]&0x80 == 0 || r[3]&0x0F != 3 || r[7] != 0 {
		t.Fatalf("bad reply % x", r)
	}
	if n2, _ := qname(append([]byte{r[0], r[1], 0, 0}, r[4:]...)); n2 != "ads.example.com" {
		t.Fatal("question not echoed")
	}
}

func TestBlockListFormats(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "l.txt")
	os.WriteFile(p, []byte("# c\n0.0.0.0 tracker.net\n||ads.example.com^\nplain.org\n*.wild.io\n! adblock comment\n"), 0o666)
	b := blockList{}
	n, err := b.load(p)
	if err != nil || n != 4 {
		t.Fatal(n, err)
	}
	for name, want := range map[string]bool{"tracker.net": true, "x.tracker.net": true, "ads.example.com": true, "example.com": false, "plain.org": true, "a.wild.io": true, "nottracker.net": false} {
		if b.blocks(name) != want {
			t.Errorf("%s: want %v", name, want)
		}
	}
}

func TestFailClosedAndForward(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		out := reply(q, 0)
		w.Header().Set("Content-Type", "application/dns-message")
		w.Write(out)
	}))
	defer srv.Close()
	c := srv.Client()
	*upstream = srv.URL
	bl := blockList{"blocked.test": true}
	if r := handle(c, bl, query("blocked.test")); r[3]&0x0F != 3 {
		t.Fatal("not NXDOMAIN")
	}
	if r := handle(c, bl, query("ok.test")); r == nil || r[3]&0x0F != 0 {
		t.Fatal("not forwarded")
	}
	// upstream gone → SERVFAIL, never a plain-DNS answer
	dead := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, n, a string) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial"}
	}, TLSClientConfig: &tls.Config{}}}
	if r := handle(dead, bl, query("ok.test")); r == nil || r[3]&0x0F != 2 {
		t.Fatal("not SERVFAIL")
	}
}
