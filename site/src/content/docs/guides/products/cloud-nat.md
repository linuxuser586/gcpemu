---
title: Cloud NAT emulator
description: groundfog emulates Cloud NAT with a NAT egress proxy container driven by routers' NAT configs, with port allocation, logging and an offline sink.
---

groundfog's `nat` Service turns Cloud Router NAT configs (`compute` v1 routers) into a NAT egress
proxy container that carries cluster workloads' egress. It is a Runtime Service, so it needs a
[container runtime](/guides/running/container-runtime/).

## What works

- Router NAT configs drive the NAT egress proxy container
- Drop or reject of uncovered egress, NAT logging
- Port allocation reporting (`getNatMappingInfo`, `getRouterStatus`)
- An offline sink that records egress instead of sending it

| Fidelity | Behaviour |
| --- | --- |
| Real | Packet egress |
| Faithful | Coverage rules, port allocation reporting, logging |
| Recorded | Exact port-allocation algorithm, NAT IP reputation |

[Fidelity](/concepts/fidelity/) explains the levels.

## Settings

`natReject` / `GROUNDFOG_NAT_REJECT=true` rejects uncovered egress immediately
instead of timing out; with `--offline` (or the offline sink switched on from the Web console),
NAT-allowed egress hits a sink that records the attempt and returns `natSinkResponse`
(`GROUNDFOG_NAT_SINK_RESPONSE`, default `503:groundfog offline: egress blocked`).

## Ports and NAT IPs

Each workload a NAT serves gets a block of `minPortsPerVm` ports (default 64, 32 with dynamic
port allocation) on ports 1024-65535 of the NAT's IPs, in address order; AUTO_ONLY NATs gain IPs
as workloads join, and on MANUAL_ONLY a workload that doesn't fit gets no ports, so its egress is
dropped and `getRouterStatus` reports `minExtraNatIpsNeeded`. NAT IPs are emulated: the NAT egress
proxy translates onto the workload's port block on its own external address, reusing a port per
destination; endpoint-independent mapping caps a workload's concurrent connections at its block,
and dynamic port allocation lets it grow to `maxPortsPerVm`. Mapping info, status and NAT logs
name the NAT IP the block stands for.

The Web console's Cloud NAT view edits NAT gateways and shows the translation log
([Web console](/guides/running/web-console/)).
