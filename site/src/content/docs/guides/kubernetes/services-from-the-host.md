---
title: Kubernetes Services from the host
description: Call a GKE cluster's Services by name from the host, through the emulator's DNS and Loopback aliases.
sidebar:
  order: 2
---

A process on the host can call a GKE cluster's Kubernetes Services by name, as its pods do (ADR
0014), on Linux, macOS and native Windows (ADR 0015). The emulator's DNS (Service endpoint `dns`,
`127.0.0.1:5353` by default) answers host queries for

- `<service>.<namespace>.svc.<cluster>.<location>.<project>.gke.internal`, always, and
- `<service>.<namespace>.svc.cluster.local`, while exactly one cluster has that Service. When a
  second cluster adds a Service of the same name, the short name stops resolving instead of
  picking one; the emulator logs a warning and `groundfog doctor` lists the collision. It resolves
  again once only one cluster has it.

The answer is a Loopback alias (`127.0.0.x`) the Service gets on the first query and keeps until
it's deleted, also across `groundfog stop` and `start` of an Instance with a data dir. The emulator
serves each of the Service's TCP ports there, so `curl http://web.default.svc.cluster.local:8080`
reaches a pod, on Linux and on a VM runtime (as on macOS and Windows) alike. Headless Services
aren't answered; ExternalName Services are answered with their CNAME. Queries from the VPC (pods,
through their node's DNS relay) are unaffected.

Pods see these connections come from the Host address of the cluster's subnetwork (ADR 0088), the
address `groundfog host-address` prints and at which pods reach the host's offered ports. So a policy
that admits the host, such as an Istio AuthorizationPolicy with `remoteIpBlocks: ["10.128.0.1/32"]`,
admits a process on the host and nothing else. The emulator picks the pod as kube-proxy would (a
ready endpoint, or a serving terminating one when none is ready, and `sessionAffinity: ClientIP`,
under which every host client is one client) and connects through that pod's node.
`internalTrafficPolicy` and topology hints don't apply. Endpoints that aren't pods on the pod
network, such as `hostNetwork` pods and EndpointSlices that name other addresses, are reached
through the ClusterIP and see a node's address. So do the pods of a node whose kernel can't
connect from another address. The node logs why, and `groundfog doctor` lists the node.

## Resolver routes

Send the two domains to the emulator's DNS with `groundfog dns install`, which adds a Resolver route
for each one. Add a `--suffix` for each emulated Cloud DNS zone the host should resolve too:

```sh
groundfog dns install                                # svc.cluster.local and gke.internal
groundfog dns install --suffix example.dev.test      # adds a public zone's DNS name
groundfog dns uninstall --suffix example.dev.test    # removes that one route
groundfog dns uninstall                              # removes every route this Instance added
```

Like `groundfog loopback`, it prints the commands, asks before running them (`--yes` skips that,
`--dry-run` only prints them) and runs only that step as root: through sudo on Linux and macOS,
and through UAC on Windows, whose dialog shows even with `--yes`. It doesn't need the Instance to
be running, and it reads the Instance's `dns` port. Running it again adds to the routes the
Instance has and moves them all to that port. It records what it changed in the user config
directory, so `uninstall` removes only that. It refuses a suffix another Instance routes, or one
that configuration it didn't write already covers, and then changes nothing.

- **Linux** (systemd-resolved): the routes are on a dummy link that the command creates,
  `groundfog-dns0` (`groundfog-dns1` and on for other Instances) (ADR 0026). They last until reboot; `groundfog doctor` reports routes that are gone. Without
  systemd-resolved it refuses and prints the address and suffixes to set up by hand.
- **macOS**: one `/etc/resolver/<suffix>` file per suffix.
- **Windows**: one NRPT rule per suffix. NRPT can't name a port, so start the Instance with
  `--port dns=53` first; `install` refuses otherwise. Then `Resolve-DnsName web.default.svc.cluster.local`
  answers from the emulator.

`groundfog status` lists the Instance's Resolver routes, marking any that are gone from the host's
resolver (`groundfog dns install` puts them back), and `groundfog doctor` reports any that are gone or
point at another port.

## Loopback aliases

Aliases come from the `127.0.0.2`–`127.0.0.254` pool that Cloud SQL instances and forwarding rules
also use. On macOS run `sudo groundfog loopback install` first; Linux and Windows route all of
`127.0.0.0/8` already and need no install. When no alias is free, or on a Mac without them, the DNS
answers SERVFAIL and the emulator logs why; `groundfog doctor` flags both. `groundfog status` lists the
Services that hold aliases. The host must allow binding a Service's port: Linux refuses ports below
1024 to non-root users unless `net.ipv4.ip_unprivileged_port_start` allows them, and those ports
aren't served. Windows has no privileged ports, but a Service port in one of Windows' excluded port
ranges isn't served on its alias (`netsh int ipv4 show excludedportrange protocol=tcp` lists them).
A Containerized Instance has no host loopback, so it doesn't answer these names.
