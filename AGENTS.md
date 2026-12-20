# Rules for contributors and AI agents

Read README.md and docs/PLAN.md first.

- **One stage at a time** (docs/PLAN.md §9). Do not start the next stage before the current one is verified on Windows and recorded in DEVELOPMENT_STATUS.md.
- **Never claim protection that is not verified.** Write down separately: verified, simulated, assumption, unsupported. Repeated test attempts must not hide instability.
- **Fail-closed.** No silent fallback to Windows DNS, the ISP or any provider. No silent downgrade from encrypted to plain.
- **Explicit approval** before any administrative change (adapter DNS, service install, firewall/WFP rules) or restart; always keep a way back (restore previous DNS, emergency recovery).
- **Never modify, disable or remove third-party rules** (Windows Firewall, ProtonVPN, ESET, AdGuard). Own rules may only make things stricter.
- **Loopback only by default.** LAN listening only after explicit approval.
- **No telemetry**, no external analytics, no query history unless the user turns it on.
- **Reuse proven code**: CLUCKIFY's CLUCKDNS/CLUCKFILTER (shared module), Unbound for recursion. No custom cryptography, no own recursive DNS engine.
- **Licences:** GPLv3-compatible only; every dependency gets an entry (licence, maintenance, why) before it is added.
- No experimental drivers without explicit approval. Defensive only.
- Documentation in English; the project owner communicates in Danish. UI in Danish and English.
