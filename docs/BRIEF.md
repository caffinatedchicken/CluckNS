# CluckNS – Your DNS. Your Rules.

**Part of the BAWK Collective**

I want to develop a lightweight, privacy-first, standalone DNS resolver for Windows 10/11, which can eventually integrate with CLUCKIFY.

The goal is to give users control over their own DNS infrastructure without requiring a centralized third-party DNS provider.

## Core philosophy

- Free and open source under GPLv3.
- No subscriptions or premium features.
- No telemetry, advertisements or accounts.
- No permanent DNS query logging by default.
- Lightweight, modular and resource-efficient.
- Standalone functionality without requiring CLUCKIFY.
- Reuse proven open-source technology wherever possible.

## 1. Autonomous DNS resolver

Investigate implementing a fully recursive local DNS resolver.

- Resolve domains directly through the root, TLD and authoritative DNS infrastructure.
- DNSSEC validation.
- QNAME minimization.
- DNS rebinding protection.
- Cache poisoning protection.
- IPv4 and IPv6 support.
- RAM-based DNS caching.
- Negative caching.
- No EDNS Client Subnet by default.
- No silent fallback to external DNS providers.

Investigate Unbound and other established open-source DNS engines before considering a custom implementation.

## 2. DNS filtering

Provide configurable protection against:

- Advertisements.
- Tracking and telemetry domains.
- Malware and phishing.
- Botnet and command-and-control domains.
- Known malicious infrastructure.
- CNAME-cloaked trackers.

Support:

- Multiple selectable blocklists.
- Custom blocklists.
- Personal allowlists and denylists.
- Domain and wildcard rules.
- Optional scheduled list updates.
- List integrity verification and rollback.
- Efficient handling of very large lists.

Investigate reusing CLUCKIFY's existing CLUCKFILTER functionality where appropriate.

## 3. DNS operating modes

Allow users to choose between:

- **Autonomous:** Fully recursive local DNS resolution.
- **Encrypted Provider:** Forwarding through DoH or DoT, with DoQ investigated.
- **Private Remote:** Connection to a personally controlled DNS server.
- **Local Network:** Optional DNS service for trusted devices, disabled by default.

Each mode should have independent settings and filtering policies.

## 4. Network security

- Optional VPN adapter binding.
- Strict VPN kill switch.
- Fail-closed operation.
- DNS leak prevention.
- No unauthorized fallback to Windows DNS.
- Optional CLUCKIFY integration.
- Configurable local listening ports.
- Loopback-only listening by default.
- Protection against unauthorized external access.
- Investigate post-quantum TLS support for encrypted DNS connections.

Recursive DNS traffic is not inherently encrypted. Clearly distinguish DNSSEC validation, encrypted transport and VPN protection.

Investigate compatibility with ProtonVPN, Windows Firewall, ESET and CLUCKIFY.

## 5. Privacy and monitoring

Provide a local dashboard showing:

- DNS requests.
- Blocked domains.
- Cache efficiency.
- Response times.
- DNSSEC validation status.
- Active resolver mode.
- VPN and network binding status.
- DNS leak test results.

Statistics should be optional and preferably stored in memory. Users must be able to disable query history completely.

No external analytics or automatic reporting.

## 6. Windows integration

- Lightweight native interface.
- System tray support.
- Dark and light themes.
- English and Danish language support.
- Optional Windows service.
- Optional system-wide DNS configuration.
- Safe restoration of previous DNS settings.
- Emergency recovery if the resolver stops working.

Changing Windows DNS settings must require explicit user approval.

## 7. CLUCKIFY and BAWK integration

Prepare an optional integration interface for:

- CLUCKDNS.
- CLUCKFILTER.
- CLUCKAUDIT.
- CLUCKLINK.
- The Coop application manager.

Investigate independent DNS profiles for individual applications and CLUCKIFY proxy endpoints.

Avoid duplicating existing functionality unnecessarily. CluckNS should remain usable independently.

## 8. Security auditing

Provide verifiable tests for:

- DNS leaks.
- VPN disconnection.
- Unauthorized DNS fallback.
- DNSSEC validation.
- Malformed DNS responses.
- Cache poisoning resistance.
- IPv6 leaks.
- Blocklist enforcement.
- Resolver crashes and recovery.
- CPU, memory and latency overhead.

Clearly distinguish verified protection, simulated protection, assumptions and unsupported functionality.

## Initial development phase

Before implementing the application:

1. Research existing open-source DNS resolvers and reusable libraries.
2. Verify GPLv3 license compatibility.
3. Investigate Windows integration and ProtonVPN compatibility.
4. Evaluate security, privacy and performance trade-offs.
5. Determine whether Unbound or another established resolver provides the strongest foundation.
6. Review existing CLUCKIFY components for potential reuse.
7. Create architecture, threat model, roadmap and research documentation.
8. Propose a staged implementation plan.

Do not invent custom cryptography or unnecessary DNS infrastructure.

Prioritize proven security, minimal resource usage, user control and independently verifiable protection.

**CluckNS**

Your DNS. Your Rules. Your Business.

WE ARE THE BAWK. Resistance is fowl-tile.