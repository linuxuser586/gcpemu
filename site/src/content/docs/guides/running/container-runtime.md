---
title: Container runtime
description: The Docker or Podman runtime Cloud SQL, GKE, Cloud NAT, Cloud Build and Managed emulators need, how the emulator picks it, and what differs on a VM runtime.
sidebar:
  order: 7
---

Cloud SQL, GKE, Cloud NAT, Cloud Build and Managed emulators need Docker Engine (>= 24) or Podman (>= 4.9,
Docker-compatible socket). On macOS, Docker Desktop, OrbStack, Colima and Podman machine work too,
and on Windows Docker Desktop and Podman machine, in Linux-containers mode.

## Which runtime

The emulator uses
`DOCKER_HOST` first, then the Docker context (`DOCKER_CONTEXT`, or the current context in
`~/.docker/config.json`), then the first well-known endpoint that responds and serves Linux
containers: a socket, or on Windows the named pipes `//./pipe/dockerDesktopLinuxEngine`,
`//./pipe/docker_engine` and `//./pipe/podman-machine-default`, in that order. If `DOCKER_HOST` or a
context other than `default` names a runtime that doesn't respond, start fails rather than using
another one, so `groundfog` and `docker` always agree. `groundfog doctor` shows the runtime it picked
and why.

## What it creates, and pruning

Everything the emulator creates is labelled
`groundfog.instance=<id>` and `groundfog.dir=<data dir>`; containers are removed on `stop`, and with `--data-dir` the volumes
holding Postgres and Kubernetes state are kept so resources survive a restart. When a data dir
is deleted, or a run crashes and never starts again, nothing reclaims its objects: `groundfog doctor`
warns about such abandoned Instance IDs, and `groundfog prune` lists their containers, networks and
volumes and removes them once you confirm (`--yes` skips the question). An ID with a running
container is never touched, except one that only test data dirs whose test has ended hold (a
test's data dir, which it locks while it runs): `doctor` labels it "(ended test)", and `prune`
stops its `groundfog` process if one is left, removes its objects even while they run, and deletes the
dir.

## cpuset for GKE

GKE nodes run k3s, which needs the cpuset cgroup controller. A rootless Podman machine (the
`podman machine init` default) doesn't give containers one, so GKE needs a rootful Podman machine:
`podman machine stop && podman machine set --rootful && podman machine start`. Rootless Podman
(or Docker) on Linux needs `cpuset` delegated to the user: put `[Service]` and
`Delegate=cpu cpuset io memory pids` in `/etc/systemd/system/user@.service.d/delegate.conf`, run
`sudo systemctl daemon-reload` and log in again. On a runtime without it, `groundfog doctor` reports
the problem and cluster and node pool create fail with `FAILED_PRECONDITION`.

## Loopback addresses on a VM runtime

On a VM runtime, host clients reach Cloud SQL instances, forwarding rules and GKE `LoadBalancer`
Services on loopback addresses: a `127.0.0.x` of their own each. A GKE cluster's endpoint is
`127.0.0.1` and a port the emulator serves, so `gcloud container clusters get-credentials` writes
a kubeconfig that works from the host. Linux and Windows route all of `127.0.0.0/8` to loopback,
so they need no loopback aliases, but macOS has only `127.0.0.1`, so there only one Cloud SQL
instance is reachable and forwarding rules and `LoadBalancer` Services share `127.0.0.1`: each on
its own port, or a free one when an earlier one holds it, as `groundfog env` shows.

That needs no container runtime. `sudo groundfog loopback install` adds `127.0.0.2`–`127.0.0.254` to `lo0` and installs
a LaunchDaemon that adds them again at boot; `sudo groundfog loopback uninstall` removes both.
`groundfog doctor` reports whether they are present. Aliases installed by earlier versions have a `/8`
netmask, which keeps mDNSResponder at 100% CPU on macOS 27; running `sudo groundfog loopback install`
again fixes them, and `groundfog doctor` flags them. A Cloud SQL instance needs port 3307 free on its
address; 5432 is served there too while it is free, so a local PostgreSQL on `127.0.0.1:5432`
doesn't keep connectors out.

## Pushing images on a VM runtime

On a VM runtime the runtime's own `docker push` and `docker pull` (and `podman push`) run inside
its VM, where `localhost` is the VM's loopback, not the host's. So when the Instance starts there,
it starts a Registry relay in the background: a container in the VM's host network that listens on
`127.0.0.1` at the registry's port and forwards to the registry through the VM relay (ADR 0043).
`docker push localhost:4561/LOCATION-docker.pkg.dev/PROJECT/REPO/IMAGE` then works on the host and
in the VM alike, with the same reference as `$GROUNDFOG_REGISTRY` and no `insecure-registries` entry,
since Docker treats loopback registries as insecure. It listens on the Instance's registry port,
so it follows `--port ar=PORT`. If something in the VM already listens there, such as a registry
container with host networking, the Instance starts without the relay, warns, and `groundfog doctor`
says what holds it. OrbStack and Colima forward a port taken inside their VM to the host too, so
the Instance binds its registry port on the host before starting the relay, and removes a relay
that a crashed run left behind first. When an Instance on the host started without the relay,
VM-side pushes reach whatever holds the port in the VM instead, so push from the host, for example
`docker save -o image.tar REF` and then `crane push --insecure image.tar REF`. A Containerized
Instance needs no Registry relay: the runtime binds its Published registry port inside the VM too,
where the runtime's own `docker push` reaches it (see [Container image](/guides/running/container-image/)).

Podman sends `localhost` registries HTTPS, so on Podman machine push with
`podman push --tls-verify=false`, or add `[[registry]]` with `location = "localhost:4561"` and
`insecure = true` to `/etc/containers/registries.conf` inside the machine (`podman machine ssh`).
That goes for an Instance on the host and a Containerized Instance alike, and `groundfog doctor`
prints that step. Podman on a Linux host needs no Registry relay, rootless too, as it pushes and
pulls in the host's network namespace; there, add the `[[registry]]` entry to
`~/.config/containers/registries.conf` (rootless) or `/etc/containers/registries.conf` (rootful)
instead, and an Instance on the host prints that step.

## Translated networks

When a subnetwork's range overlaps another network on the host, its container network runs on a
free range instead and keeps the subnetwork's addresses on a VLAN of each container's interface
(a Translated network, ADR 0004). That needs VLAN (8021q) support in the runtime's kernel, which on
macOS is the VM's kernel. Without it, only the Translated network fails, with an error naming the
runtime; give the subnetwork a range that doesn't overlap, and everything else keeps working.

<!-- `just prerelease` writes this table's cells (prerelease/hostinstance_test.go). -->

| Runtime | VLAN (8021q) support |
| --- | --- |
| Docker Desktop | supported (4.100.1) |
| Colima | supported (0.10.3) |
| OrbStack | supported (2.2.5) |
| Podman machine | supported (6.1.4) |

## The Sidecar agent

The emulator copies a static linux groundfog binary into containers as a Sidecar agent, for the
runtime's architecture. On a linux host of that architecture it's its own executable. Otherwise
it uses `GROUNDFOG_AGENT_BINARY`, then `groundfog-linux-<arch>` next to the executable, then the copy
cached in the instance directory under `agent/<version>/linux-<arch>/`. A release build (`vX.Y.Z`)
with none of these copies it out of the published image of the same version (`ghcr.io`, then
Docker Hub) and caches it. A dev build needs `just agent` instead. A binary for the wrong
architecture fails the start with an error naming both.

## Per-Product settings

Cloud NAT's, GKE's and Cloud Build's own settings are on their pages:
[Cloud NAT](/guides/products/cloud-nat/), [GKE](/guides/products/gke/) and
[Cloud Build](/guides/products/cloud-build/). [GKE sizing](/guides/kubernetes/gke-sizing/) gives
the memory and CPUs the Runtime machine needs for GKE.
