# Roadmap

See docs/PLAN.md §9 for details.

| Stage | Content |
|---|---|
| S0 | Shared module `dnscore` (CLUCKDNS + CLUCKFILTER) used by CLUCKIFY and CluckNS |
| S1 | Front on 127.0.0.1:5353 (no system change): Encrypted Provider mode, filtering, in-memory stats, CLI test tool |
| S2 | Autonomous mode with a bundled, checksum-verified Unbound (DNSSEC, QNAME minimisation, no ECS, loopback only) |
| S3 | VPN binding / kill switch, Private Remote mode |
| S4 | System-wide DNS switch with approval, restore, recovery; WFP leak rule (stricter only) |
| S5 | Native GUI: tray, dashboard, DA/EN, themes; optional Windows service; LAN mode (off by default) |
| S6 | CLUCKIFY / BAWK integration via manifest |
