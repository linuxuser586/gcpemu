---
title: VPC workloads reaching the host
description: Offer a host port at a subnetwork's Host address, so pods reach a process on the host as if it were a pod.
sidebar:
  order: 5
---

A process on the host can stand in for a pod (ADR 0014), on Linux, macOS and native Windows (ADR
0015): offer its port, and workloads on a subnetwork reach it at the subnetwork's Host address,
which forwards to `127.0.0.1` on the host. The process only needs to listen on loopback.

```sh
groundfog offer 8080 53/udp --subnetwork projects/my-project/regions/us-central1/subnetworks/default
# prints the Host address, e.g. 10.128.0.1: point an EndpointSlice at 10.128.0.1:8080
groundfog host-address --subnetwork projects/my-project/regions/us-central1/subnetworks/default
groundfog withdraw 8080 --subnetwork projects/my-project/regions/us-central1/subnetworks/default
```

Where the host routes to the network (Linux), the Host address is the network's gateway and the
emulator binds the offered port there, so offering a port that a process holds on `0.0.0.0` or
`[::]` fails: have it listen on `127.0.0.1` instead. On a VM runtime (as on macOS and Windows) the
VM relay holds the address. Ports that aren't offered aren't reachable. The Host address and the
offers survive `groundfog stop` and `start` of an Instance with a data dir, and `groundfog status` lists
them.

The other direction, a host process calling a cluster's Services by name, is
[Kubernetes Services from the host](/guides/kubernetes/services-from-the-host/).
