---
title: Cloud DNS emulator
description: groundfog emulates Cloud DNS zones, record sets and changes, with an authoritative DNS server, response policies and DNSSEC signing.
---

groundfog's `dns` Service emulates Cloud DNS and runs an authoritative DNS server for its zones
(port 5353, UDP and TCP, by default) that forwards other names to the host's resolver
(`--dns-no-forward` turns that off).

## What works

- Zones, record sets, changes and zone IAM policies
- Server policies (recorded), and response policies applied to bound VPC networks
- An authoritative UDP/TCP server with forwarding; private zones answer only on the networks they
  are bound to
- DNSSEC keys and online signing

| Fidelity | Behaviour |
| --- | --- |
| Real | DNS server |
| Faithful | Zones, record sets, changes, DNSSEC keys and signing (online, with minimally covering denial; ADR 0100) |
| Recorded | Anycast name servers, DNSSEC key rotation and `transfer` state, zone walking through NSEC/NSEC3 |

[Fidelity](/concepts/fidelity/) explains the levels. To resolve a zone's names from the host, add
a Resolver route with `groundfog dns install --suffix <zone>`
([Kubernetes Services from the host](/guides/kubernetes/services-from-the-host/#resolver-routes)).
