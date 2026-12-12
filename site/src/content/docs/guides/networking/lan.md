---
title: Serve the LAN
description: Bind beyond loopback, or expose only load balancers, GKE clusters, the registry, Cloud SQL or the Google front end to other machines.
sidebar:
  order: 1
---

## Binding beyond loopback

`--bind` (e.g. `0.0.0.0`) exposes every listener beyond this host, with a warning, and is
refused with IAM `off` unless `--i-understand-this-is-insecure` is passed. The admin API
(`/_emu/`) and the Web console then need an admin token
([ADR 0006](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0006-admin-token-guards-admin-api.md)):
a random one per start, or `GROUNDFOG_ADMIN_TOKEN` (at least 32 characters). `groundfog start`
prints the console URL with the token on stderr, and opening it swaps the token for a cookie;
scripts send it in the `X-Groundfog-Admin-Token` header. `groundfog` commands on the same host
read it from the instance directory, `groundfog admin token` prints it, and `groundfog env`
exports it as `GROUNDFOG_ADMIN_TOKEN`. `GET /_emu/v1/health` and `/ready` stay open for probes,
and the public GCP APIs are governed by IAM as usual.

The flags below expose one part of an Instance on a LAN address instead, and leave everything else
on `--bind`. None of them needs `--i-understand-this-is-insecure`
([ADR 0011](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0011-lan-binding-requires-credentials.md)).

## Load balancers: `--lb-bind`

To reach a load balancer from another device (say, a phone on the LAN), pass
`--lb-bind <address>` (repeatable; `lbBind` / `GROUNDFOG_LB_BIND`). Every forwarding rule, and
every port of a GKE LoadBalancer Service, is then also served on `<address>:<its port>`, while the admin API, the API gateway and every other Data
plane stay on `--bind`. Nothing else is exposed, so `--lb-bind` doesn't need
`--i-understand-this-is-insecure`. The emulator binds the port itself when it can. When the port is
privileged (`net.ipv4.ip_unprivileged_port_start` above it), a labelled `groundfog-<id>-lb-lan`
container on the host network listens there and relays to the emulator. That fails on a VM
runtime, whose host network is the VM's. On macOS no container is used: a forwarding rule or
Service on a port below 1024 listens on the wildcard address, which serves only loopback and
`--lb-bind` addresses. If two of them share a port, only one gets the address: the one whose own
listener is on the wildcard address there, else a forwarding rule before a Service, and otherwise
the first by name. The other gets it once the first goes, and
`groundfog doctor` lists it meanwhile. A Service's `status.loadBalancer.ingress` lists each `--lb-bind`
address it serves after its own address, for every client, except in a cluster that runs k3s's
servicelb (Docker on Linux), which keeps its nodes' addresses there. `groundfog status` lists each
rule's addresses as `lb-lan:<name>`, and each Service's as `lb-lan:gke:<project>/<location>/<cluster>/<namespace>/<name>`,
and `groundfog doctor` checks the addresses before start and lists them while running.

## GKE and the registry: `--gke-bind` and `--ar-bind`

To manage GKE clusters and push images from another machine (say, Argo CD and BuildKit in
another cluster on the LAN), pass `--gke-bind <address>` and `--ar-bind <address>` (both
repeatable; `gkeBind` / `GROUNDFOG_GKE_BIND`, `arBind` / `GROUNDFOG_AR_BIND`). As with `--lb-bind`,
the admin API and every other listener stay on `--bind`, and neither flag needs
`--i-understand-this-is-insecure`.

- `--gke-bind`: each cluster's Kubernetes API is also served on `<address>:<a port of its own>`,
  kept across restarts, and the API server's certificate covers the address.
  `<data-dir>/kubeconfig-lan` points at the first address with the cluster's admin client
  certificate, and `GET /container/_emu/kubeconfig?cluster=…&lan=true` (or `lan=<address>`)
  returns the same for one cluster. Service account tokens and emulator IAM access tokens work
  too. Anonymous requests are refused, and an unknown bearer token no longer maps to the
  default principal at any IAM enforcement level, on loopback as well.
- `--ar-bind`: the registry is also served on `<address>:<the registry's port>`, falling back
  to a free port when that one is taken. It serves TLS with a certificate from the instance CA,
  so clients trust `<data-dir>/ca.pem` (for docker, as
  `/etc/docker/certs.d/<address>:<port>/ca.crt`). Every request needs credentials, whatever the
  IAM enforcement level: `docker login -u oauth2accesstoken -p <access token>`, or `-u _json_key`
  with a service account key for a long-lived one such as BuildKit's. IAM permissions are then
  checked as on loopback. Clients are challenged for Basic credentials, because crane and ko
  refuse a token realm on a private IP address.

`groundfog status` lists the addresses as `gke-lan:<context>` and `ar-lan`.

## Cloud SQL: `--sql-bind`

To reach Cloud SQL from another machine, pass `--sql-bind <address>` (repeatable; `sqlBind` /
`GROUNDFOG_SQL_BIND`). Every instance with a public IP is then also served there, and, as with
`--gke-bind`, nothing else is exposed and no `--i-understand-this-is-insecure` is needed:

- Postgres is served on `<address>:<a port of its own>`: the instance's loopback host port when
  that is free on the address, kept across restarts. `groundfog status` lists it as
  `sql-lan:<connection name>`, so `psql "host=<address> port=<port> user=postgres"`. Postgres's
  own password authentication applies to built-in users, and IAM database users need an access
  token the Instance issued, whatever the IAM enforcement level. Authorized networks match the
  LAN client's own address, as on GCP: `192.168.1.0/24` admits a client at `192.168.1.7`, and
  `127.0.0.1/32` admits none. That holds for a client on the emulator's machine that dials the
  address too; only the instance's loopback host port and public IP match `127.0.0.1/32`
  ([ADR 0030](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0030-sql-bind-relay-tells-the-sidecar-agent-the-lan-callers-address.md)).
- Port 3307 on the address serves the Cloud SQL Auth Proxy and the connectors for every
  instance. They all dial `<address>:3307`, so it routes each connection by the TLS server name
  they send, the instance's `dnsName` (`<id>.<region>.sql.goog.`, which its server certificate
  names; [ADR 0028](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0028-connectors-reach-every-instance-on-a-lan-address-by-its-dnsname.md)).
  A connector that sends none reaches the address's only instance, if it has just one.
- A caller that arrives through the LAN, through `--gfe-bind` or at a `--bind` or `--sql-bind`
  address beyond loopback, is told `<address>` as the instance's only `ipAddresses` entry
  (`PRIMARY`), and no address for an instance with no public IP. Callers on the emulator's
  machine still see the instance's own addresses. With `--gfe-bind` too, the Auth Proxy on another
  machine works with an access token the Instance issued, for example
  `cloud-sql-proxy --token <token> <connection name>` with `sqladmin.googleapis.com` pointed at
  the `--gfe-bind` address.

## Real Google hostnames: `--gfe-bind`

For clients on another machine that call Google by its real hostnames and take no Endpoint override, such
as Argo Workflows' GCS artifact driver, pass `--gfe-bind <address>` (repeatable; `gfeBind` /
`GROUNDFOG_GFE_BIND`). The Google front end is then also served on `<address>:443`
(`--port gfe-lan=N` for another port), with certificates from the instance CA, for every name it
serves: `storage.googleapis.com`, `oauth2.googleapis.com`, `iam.googleapis.com`,
`LOCATION-docker.pkg.dev` and the rest. Point that machine's DNS for those names at the address
and have it trust `<data-dir>/ca.pem`. Port 443 is privileged on Linux: when an unprivileged
emulator can't bind it, a labelled `groundfog-<id>-gfe-lan` container on the host network listens
there instead and relays each connection, still encrypted, to the Google front end. That needs a
container runtime that isn't a VM runtime, an emulator that isn't a Containerized Instance (a
container on the host's network qualifies) and no `--port gfe-lan`; otherwise run `sudo sysctl net.ipv4.ip_unprivileged_port_start=443`.
`groundfog doctor` checks which applies. Nothing else is exposed
([ADR 0021](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0021-google-front-end-on-the-lan.md)):

- Every request needs credentials, whatever the IAM enforcement level: a bearer token the
  Instance issued, or a signed URL or V4 signature for the Cloud Storage XML API. The token
  endpoint (`https://oauth2.googleapis.com/token`) takes only a service account key's JWT-bearer
  grant, in the request body. The registry behaves as with `--ar-bind`, so containerd pulls with `_json_key`.
- A service account key created through a real hostname (through the Google front end, from the LAN,
  a pod or Host mode) has `token_uri` `https://oauth2.googleapis.com/token` and
  `universe_domain` `googleapis.com`, so it works unmodified on the other machine. Keys created at
  the API gateway's address keep the gateway's `token_uri` and the Invalid universe. To make one
  on the emulator's machine, call `iam.googleapis.com` through the Google front end in Host mode.
  With OpenTofu, set `iam_custom_endpoint = "https://iam.googleapis.com/v1/"` in the provider
  that creates the `google_service_account_key`.
- A read of a bucket the Instance doesn't have that carries none of the Instance's credentials,
  such as the Go module proxy's downloads from `proxy-golang-org-prod`, is a Read-through: the
  Instance reads it from real Cloud Storage. This is the one case in which the emulator calls Google, and it never does with
  `--offline`.
- The admin API and the Web console are not served there.

`groundfog status` lists the addresses as `gfe-lan`.

To share whole Projects between two machines' Instances instead, see
[Linked Instances](/guides/networking/linked-instances/).
