# Development status

## 2026-12-20 – preview spike (owner asked "just to see") – NOT a stage, NOT protection
- `cmd/cluckns-spike`: standard library only. UDP DNS on 127.0.0.1:5353 (refuses non-loopback), blocks names from list files (domains, hosts, `||domain^`, `*.` formats; a listed domain blocks its subdomains) with NXDOMAIN, forwards everything else as RFC 8484 DoH POST to Quad9, dialled by IP (9.9.9.9:443) with certificate check for dns.quad9.net so no plain lookup is needed, no system proxy. Upstream error → SERVFAIL (fail-closed). Console counts every 30 s; `-v` shows queries live, nothing stored.
- **Tested here:** question parsing, NXDOMAIN reply, list formats, forward through a local TLS DoH test server, dead upstream → SERVFAIL. **Not tested here:** the real Quad9 path (no internet in the build environment), Windows.
- **Owner test on Windows (2026-12-20 15:15–16:44):** 127.0.0.1:5353 refused (Windows mDNS owns it) → default changed to 5454. On 5454 the preview listens, but **no packet ever arrives** – not from `nslookup`, and not from a plain 3-byte UDP send from PowerShell (`-v` shows nothing). AdGuard paused: same. → Something on the machine blocks loopback UDP *to this new, unsigned exe*. Suspects: ESET firewall, CLUCKIFY's own app blocking/learning, ProtonVPN. Next: check ESET's firewall log and CLUCKIFY's log for `cluckns-preview.exe`. **Finding for the real CluckNS:** coexistence with ESET/CLUCKIFY/AdGuard must be designed and tested, and the app must detect "listening but nothing arrives" and say so.
- **Not included (on purpose):** TCP, CNAME inspection, DNSSEC, IPv6 listener, system DNS change, service. It will be replaced by S1 built on the shared module; it does not count as S0/S1.

## 2026-12-20 – repository created, planning
- Owner's brief: docs/BRIEF.md. Research, architecture, threat model and stages: docs/PLAN.md (first written in the CLUCKIFY repo, moved here).
- **Implemented:** nothing. **Tested:** nothing.
- Next: **S0** – extract CLUCKIFY's CLUCKDNS + CLUCKFILTER into a shared Go module that both apps use; CLUCKIFY must keep passing all its tests.
