---
title: Container image
description: Run groundfog as a container, trust its CA from the host, give it the Docker socket for Cloud SQL and GKE, and use it as a GitHub Actions service container.
sidebar:
  order: 8
---

Each release is also a multi-arch (amd64, arm64) distroless image, running as a non-root
user, at `docker.io/groundfog/groundfog` and `ghcr.io/groundfog-dev/groundfog`. It is tagged
`X.Y.Z`, `X.Y`, `X` and `latest`; a prerelease gets only its exact version.

```sh
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 \
  -v groundfog:/data groundfog/groundfog:0
docker exec groundfog /groundfog status
```

The image runs on Linux, macOS and Windows hosts. In PowerShell, continue lines with a backtick
instead of `\`:

```powershell
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 `
  -v groundfog:/data groundfog/groundfog:0
docker exec groundfog /groundfog status
```

The image is Linux-only, as are k3s, PostgreSQL and the Sidecar agent it starts (ADR 0015), so
Docker Desktop in Windows-containers mode can't run it: `docker run` fails with "no matching
manifest". Choose "Switch to Linux containers" in Docker Desktop's menu first.

The image binds `0.0.0.0` at IAM enforcement level audit, keeps state in `/data` (mount a volume to
keep it across containers, or set `GROUNDFOG_EPHEMERAL=true`), and reports healthy once every
Service is ready (`groundfog status --ready`). Because it is not bound to loopback, the admin API
and the Web console need the admin token (see [Serve the LAN](/guides/networking/lan/)): `docker logs groundfog`
shows the console URL with it, `docker exec groundfog /groundfog admin token` prints it, and
`-e GROUNDFOG_ADMIN_TOKEN=...` sets it.

`docker exec groundfog /groundfog doctor` checks the container, not the host: CA trust and the
host-only checks (loopback aliases, Windows' excluded port ranges) are notes for the host, and
every fix names a `docker run` flag or a host command.

`--lb-bind`, `--gke-bind`, `--ar-bind`, `--gfe-bind`, `--sql-bind` and `--link-bind` serve the LAN
only from the host's network. On Linux, run the image with `--network host` and they work as documented. On a bridge
network they bind only the container's own addresses, which only container networks reach, and
the emulator warns at start. Publishing a port on a LAN address is no substitute: the published
listeners are `--bind`'s, which don't require credentials, and the certificates don't name the
host's address. On a VM runtime (Docker Desktop, Podman machine), use the native binary instead
([ADR 0011](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0011-lan-binding-requires-credentials.md)).

## Trusting the CA on the host

The container creates its own CA in `/data`, which the host doesn't trust, so HTTPS from the host
to load balancers and the Google front end fails verification until you trust it. Print the CA
certificate and install it with the native binary on the host:

```sh
docker exec groundfog /groundfog ca print > groundfog-ca.pem
groundfog --instance container ca install --cert groundfog-ca.pem
```

`podman exec` works the same, as does `docker cp groundfog:/data/ca.pem groundfog-ca.pem`; `--cert -`
reads the certificate from stdin, and then needs `--yes`, since stdin can't also confirm.
`--cert` needs `--instance`, which names the trust entries, so the container's CA doesn't replace
a native instance's; `ca install --cert` trusts it in the same stores as `groundfog ca install`
and never touches an instance data directory. Keep `groundfog-ca.pem`: remove the trust with
`groundfog --instance container ca uninstall --cert groundfog-ca.pem`, or run that before removing the
container or its volume. After `ca rotate` in the container, uninstall with the old file, then
print the new certificate and install it again. A persistent `/data` volume keeps the same CA
across containers, while a container without one has a new CA each time. To trust it per client
without installing it, use `curl --cacert groundfog-ca.pem` or `SSL_CERT_FILE=groundfog-ca.pem`.

## Load balancers and the registry from the host

A load balancer forwarding rule listens on a loopback address inside the container, which `-p`
never forwards to, so each rule is also served on a port the container publishes (ADR 0012), and
`groundfog env` prints the host side of that port as the rule's `GROUNDFOG_LB_*` variables (see
[Service endpoints](/reference/service-endpoints/)). Without the Docker socket,
publish each rule's port at the same host port (`-p 127.0.0.1:8080:8080`); the first rule on a
port is served there. With the socket, the emulator reads its own published ports: a rule takes
its own port when the container publishes it (`-p 127.0.0.1:28080:8080` gives
`GROUNDFOG_LB_<NAME>=127.0.0.1:28080`, while the name is unique), and otherwise a free port of
`--port-range` when that range is published (see below). A rule with no free published port has
no `GROUNDFOG_LB_*` variable; the
emulator logs what to publish, `groundfog doctor` lists it, and it is served once a port frees.

To push images to a Containerized Instance's registry, publish the registry port at the same host
port (`-p 127.0.0.1:4561:4561`, or the port `--port ar=PORT` gives it): `$GROUNDFOG_REGISTRY` is the
container-side address, like every endpoint `groundfog env` prints. On a VM runtime the runtime binds
that port inside its VM too, so its own `docker push` and `docker pull` work against
`$GROUNDFOG_REGISTRY` as well as the host's, with no `insecure-registries` entry. On Podman machine,
see the Podman step under [Container runtime](/guides/running/container-runtime/#pushing-images-on-a-vm-runtime).

A container on the host's network (`--network host`) isn't a Containerized Instance, and runs as
on the host. When the runtime can't tell (no Docker socket, or it can't find the emulator's
container), set `--containerized=false` to say so (see [below](#a-container-on-the-hosts-network)).

## Cloud SQL, GKE and Cloud NAT: the Docker socket

Cloud SQL, GKE and Cloud NAT start containers of their own, so they need the host's Docker
socket (Docker-outside-of-Docker). Without the socket the image starts every other Service and
logs which it skipped. With it, the emulator stays unprivileged and non-root; it needs only the
socket's group:

```sh
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(docker run --rm -v /var/run/docker.sock:/s busybox:1.38 stat -c %g /s)" \
  groundfog/groundfog:0 start --ephemeral
```

```powershell
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 `
  -v /var/run/docker.sock:/var/run/docker.sock `
  --group-add "$(docker run --rm -v /var/run/docker.sock:/s busybox:1.38 stat -c %g /s)" `
  groundfog/groundfog:0 start --ephemeral
```

The `--group-add` line reads the socket's group the way the runtime mounts it, so the same line
works from bash, zsh and PowerShell on every host: on a VM runtime the socket inside the VM
belongs to `root`, and the line gives `0`. In Git Bash, MSYS path conversion rewrites every
container path in these examples, so run `export MSYS_NO_PATHCONV=1` first, or double each
leading slash (`//var/run/docker.sock`, `//s`, `//groundfog`).

Podman serves the same API on a socket of its own (best-effort): put its path in place of the
host side of both `-v` mounts above, keeping `/var/run/docker.sock` and `/s` in the container.
Rootless Podman on Linux serves `$XDG_RUNTIME_DIR/podman/podman.sock`; a rootful Podman machine
on macOS and Windows (`podman machine set --rootful`) serves `/run/podman/podman.sock`. Where
SELinux enforces, as in a Podman machine, add `--security-opt label=disable` to both `docker run`
lines, or SELinux denies the container the socket (`stat: can't stat '/s': Permission denied`).

The emulator finds its own container and joins the networks it creates (taking each
subnetwork's reserved second-to-last address), so it works on a normal bridge or compose
network as well as with `--network host`. Privileged GKE nodes get their privilege from the
Docker daemon, not from the emulator's container. From the host:

- Cloud SQL instances are published on `127.0.0.1` (`GROUNDFOG_SQL_*` ports, as on the host).
  The Cloud SQL Auth Proxy and connectors dial an instance's `PRIMARY` address on port 3307:
  off a VM runtime its IP on the emulator's bridge networks, which a Linux host reaches
  directly. On a VM runtime, see below.
- `GET /container/_emu/kubeconfig?cluster=projects/P/locations/L/clusters/C` returns a
  kubeconfig whose server is the cluster's API published on `127.0.0.1`; the Connect gateway
  (`/connectgateway/v1/...`) works through the API gateway port.
- A GKE `LoadBalancer` Service's ingress is a node address that a Linux host reaches directly:
  servicelb's on an ordinary network, and on a Translated network every Ready node's
  Fallback-range address, served by the cluster itself (`groundfog env` prints the first). On a VM
  runtime, see below.
- Use `--ephemeral` (or a volume on `/data`): stopping an ephemeral instance removes all of its
  containers, networks and volumes, while a persistent one keeps them for its next start.

## On a VM runtime

On a VM runtime (Docker Desktop, OrbStack, Colima, Podman machine; every runtime on a macOS or
Windows host) the host can't route to container addresses inside the VM, so the emulator serves
each GKE `LoadBalancer` Service on a port its own container publishes (ADR 0012), as it does
forwarding rules on any runtime. Start it with `--port-range` and publish that range on the same
container and host ports:

```sh
docker run -d --name groundfog -p 127.0.0.1:4562:4562 -p 127.0.0.1:20000-20019:20000-20019 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(docker run --rm -v /var/run/docker.sock:/s busybox:1.38 stat -c %g /s)" \
  groundfog/groundfog:0 start --ephemeral --port-range 20000-20019
```

```powershell
docker run -d --name groundfog -p 127.0.0.1:4562:4562 -p 127.0.0.1:20000-20019:20000-20019 `
  -v /var/run/docker.sock:/var/run/docker.sock `
  --group-add "$(docker run --rm -v /var/run/docker.sock:/s busybox:1.38 stat -c %g /s)" `
  groundfog/groundfog:0 start --ephemeral --port-range 20000-20019
```

A Service takes its own port when the container publishes it at the same host port
(`-p 127.0.0.1:8080:8080`), and otherwise a free port of the range. Its ingress is the host IP
of that binding (`127.0.0.1`), and the port appears only in `groundfog env`
(`GROUNDFOG_GKE_<CLUSTER>_<NAMESPACE>_<SERVICE>_<PORT>`) and the Web console. Only TCP ports are
served. When no published port is free, the Service has no ingress and the emulator logs a
warning saying what to publish. Forwarding rules without their own published port take ports
from the same range, and whoever binds a port first gets it. In any Containerized Instance
with a `--port-range`, the Google front end's dynamic port stays out of the range, so the range is
left for Services and forwarding rules. A container on the host's network takes it from the range,
as on the host.

The emulator guesses from the runtime's info that it is on a VM runtime: Docker Desktop (on any
host) and OrbStack are recognized. Set `GROUNDFOG_VM_RUNTIME=true` (or `--vm-runtime true`) on
Colima and Podman machine, or `false` to keep node addresses; the default is `auto`. Podman
machine on Windows can't be recognized either: its WSL2 kernel looks the same as Docker Engine
installed inside a WSL distribution, which isn't a VM runtime from that distribution.
`docker exec groundfog /groundfog doctor` prints the decision, warns when no `--port-range` port is
published, lists forwarding rules with no published port, and flags clusters last started under
the other decision; restarting the emulator recreates their servers with the current one.

On a VM runtime each Cloud SQL instance with a public IP publishes port 3307, and 5432 when it
is free, on a `127.0.0.x` of its own, and reports that address as its `PRIMARY` IP, so the Auth
Proxy, the connectors and `psql` work from the host as with the native binary (ADR 0012). Every
connector dials port 3307, so instances can't share an address, and the emulator can't see from
inside its container whether the host has the loopback aliases `127.0.0.2`–`127.0.0.254`.
`GROUNDFOG_LOOPBACK_ALIASES` (`--loopback-aliases`, `loopbackAliases`) says whether to use them:

- `auto` (the default) uses them on Docker Desktop, and falls back to `127.0.0.1` when Docker
  Desktop refuses a loopback alias the host lacks. Elsewhere it uses only `127.0.0.1`: OrbStack and
  Colima accept a loopback alias binding and never forward it, so the address would time out.
- `true` uses them on any runtime, with the same fallback.
- `false` uses only `127.0.0.1`.

With only `127.0.0.1`, one public instance at a time serves host clients there, and creating or
starting a second fails with `FAILED_PRECONDITION` naming the first. Linux and Windows hosts
already have the loopback aliases: all of 127.0.0.0/8 is loopback there, so on a Windows host
`true` is safe on any runtime. A macOS host has none until `sudo groundfog loopback install` is run
from the native binary. Once the host has them, set `GROUNDFOG_LOOPBACK_ALIASES=true` on VM
runtimes other than Docker Desktop. A local PostgreSQL on `127.0.0.1:5432` doesn't get in the
way: the instance is then served on 3307 only.
`groundfog doctor` prints the decision next to the VM-runtime one, each public instance's host
address, and whether the runtime has refused a loopback alias. Instance containers are recreated on
every start, so a changed setting takes effect when the emulator restarts.

## A container on the host's network

A container on the host's network runs as on the host. It isn't a Containerized Instance, so
forwarding rules aren't served on published ports, the Google front end's dynamic port comes
from `--port-range`, the gfe-lan relay serves `--gfe-bind`'s port 443, and `groundfog doctor` checks
the `--*-bind` addresses and the unprivileged port start as the host's. With the Docker socket,
the emulator asks the runtime to find its own container and whether that container is on the
host's network. When the runtime finds it, the runtime's answer always wins. Without the socket, or when the runtime can't find the container,
`GROUNDFOG_CONTAINERIZED` (`--containerized`, `containerized`) decides:

- `auto` (the default) treats any container as a Containerized Instance, and logs a warning
  saying so. `groundfog doctor` warns about it too. Forwarding rules are then served as without the
  socket.
- `true` treats the emulator as a Containerized Instance.
- `false` declares a container on the host's network, which runs as on the host.

When `true` or `false` disagrees with the runtime, the runtime wins and the emulator logs a
warning naming both.

## As a GitHub Actions service container

The job waits for the health check:

```yaml
services:
  groundfog:
    image: groundfog/groundfog:0
    ports: ["4562:4562", "4443:4443", "8085:8085"]
env:
  STORAGE_EMULATOR_HOST: http://localhost:4443
  PUBSUB_EMULATOR_HOST: localhost:8085
```
