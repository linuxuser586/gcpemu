---
title: Application Load Balancer emulator
description: groundfog emulates Application Load Balancers with an in-process L7 proxy, URL maps, NEG and bucket backends, health checks and frontend and backend mTLS.
---

groundfog's `lb` Service emulates the Application Load Balancer resources of the Compute Engine
API and serves them with an in-process L7 proxy. Each forwarding rule listens on the host, at the
address `groundfog env` prints as `GROUNDFOG_LB_*` ([Service endpoints](/reference/service-endpoints/)).
Certificates come from the `certs` Service: Certificate Manager and Network Security, with managed
certificates issued by the Instance CA.

## What works

- Forwarding rules, target proxies, URL maps, backend services and backend buckets, health checks,
  SSL certificates and policies
- The in-process L7 proxy, with frontend and backend mTLS, NEG and bucket backends, and access logs
- Custom error responses on global external Application Load Balancers
- [Cloud CDN](/guides/products/cloud-cdn/) on backend services and buckets
- Cloud Armor policies, TCP/SSL/gRPC proxies and legacy health checks are recorded

| Fidelity | Behaviour |
| --- | --- |
| Real | HTTP/TLS proxying |
| Faithful | URL map semantics, custom error responses on global external Application Load Balancers, health checks, backend mTLS, managed-cert lifecycle |
| Recorded | Global anycast, regional failover, capacity scaler, Cloud Armor, custom error response policies on other load balancers |

[Fidelity](/concepts/fidelity/) explains the levels.

## Reaching a load balancer

From the host, use the `GROUNDFOG_LB_*` address. Pods reach an external load balancer by its
public address, as on GCP: the emulated DNS answers them with the forwarding rule's own IP (host
clients still get the local listener), and the `lb-edge` container serves those IPs on the
external network. Nodes with external IPs route them to it directly, and the backend sees the
node's address; private nodes go through Cloud NAT, so they need one, and the backend sees the
NAT's address (ADR 0007).

From another device on the LAN, pass `--lb-bind` ([Serve the LAN](/guides/networking/lan/#load-balancers---lb-bind)).
`groundfog wait --for lb/health=…` blocks until every backend is healthy
([Wait for resources](/guides/running/wait-for-resources/)). The Web console's Load Balancer view
tests a URL against a URL map and traces live traffic ([Web console](/guides/running/web-console/)).
