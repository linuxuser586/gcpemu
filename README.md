# groundfog

A single Go binary that emulates a subset of Google Cloud's Products on a workstation or in CI, so the
same OpenTofu modules, client SDKs and application code that target GCP run unmodified
except for Endpoint overrides. See [the SRS](docs/srs.md).

## Status

Milestones **M1** (core, IAM, Cloud Storage, Pub/Sub, Cloud DNS, Artifact Registry),
**M2** (compute networking, Cloud SQL, GKE, Cloud NAT) and **M3** (Application Load Balancer,
Cloud CDN, backend mTLS, Certificate Manager, Host mode) are implemented. The full SRS 11.2
Reference stack (steps 1–10) passes on linux/amd64 (`just e2e`).

| Area | Package | Highlights |
| --- | --- | --- |
| Core | `internal/…` | CLI, API gateway (REST + gRPC on one port), admin API, store (memory/bbolt), seed files, fault injection, request log |
| IAM | `services/iam` | Service accounts and keys, roles, policies with conditions, IAM v2 deny policies on projects, audit/enforce, OAuth2 token endpoint, IAM Credentials, metadata server, STS/WIF (OIDC exchange; AWS and SAML providers managed only), Service Usage (enabled APIs per project) |
| Cloud Storage | `services/gcs` | JSON + XML APIs, resumable uploads, generations/preconditions, checksums, V4 signed URLs, notifications, lifecycle, HMAC, legacy ACLs, managed folders with IAM |
| Pub/Sub | `services/pubsub` | gRPC + REST, streaming pull, ordering, DLQ, filters, push with OIDC, exactly-once, snapshots/seek, schemas; Cloud Monitoring's subscription metrics (`num_undelivered_messages`, `oldest_unacked_message_age`, `dead_letter_message_count`) through `timeSeries.list` |
| Secret Manager | `services/secrets` | gRPC + REST, global and regional secrets, versions and aliases, IAM, expiry and delayed destruction on the Emulator clock, Pub/Sub event notifications, managed rotation of Cloud SQL passwords |
| Cloud DNS | `services/dns` | Zones, record sets, changes, zone IAM policies; server policies (recorded); response policies applied to bound VPC networks; authoritative UDP/TCP server with forwarding |
| Artifact Registry | `services/ar` | Repositories API with Operations; OCI Distribution v1.1 registry with referrers; pull-through cache, remote and virtual repositories |
| Compute networking | `services/compute` | Networks, subnetworks, firewalls, routes, addresses, routers, zonal/regional/global NEGs, operations; servicenetworking; subnetworks realised as container networks; VPC peering (recorded) |
| Cloud NAT | `services/compute`, `services/nat` | Router NAT configs drive the NAT egress proxy container; drop/reject, logging, offline sink |
| Cloud SQL | `services/sql` | sqladmin v1beta4/v1 over real PostgreSQL 14–18 containers; connector (3307), IAM DB auth, authorized networks, private IP, backups (incl. the backups API and final backups on delete, and backups retained after it), point-in-time clone from archived WAL kept to `transactionLogRetentionDays` on the database clock (`groundfog time advance` does not age the WAL archive or move the Recovery window), import/export, `executeSql` (Data API) |
| GKE | `services/gke` | container v1 (gRPC + REST) over real k3s clusters; node pools, IAM-backed kube auth, Workload Identity, private nodes via NAT, NEG sync, Ingress (`gce`) and Gateway API (`gke-l7-global-external-managed`, `gke-l7-gxlb`) controllers building load balancers, real-hostname Google APIs in pods; Connect gateway (`connectgateway` v1) to each cluster's Kubernetes API; Gateway API CRDs, the Secret Manager add-on (`secrets-store-gke.csi.k8s.io`) and SecretSync from cluster settings; system metrics over OTLP; node image GC against the node pool's `diskSizeGb` and `kubeletConfig` image GC thresholds, and a free-space floor on the Runtime disk (ADR 0073) |
| Application Load Balancer | `services/lb` | Forwarding rules, proxies, URL maps, backend services/buckets, health checks, SSL certs/policies; in-process L7 proxy with frontend/backend mTLS, NEG and bucket backends, access logs; Cloud Armor policies, TCP/SSL/gRPC proxies and legacy health checks (recorded) |
| Cloud CDN | `services/cdn` | Cache modes, keys, TTLs, revalidation, negative caching, signed URLs/cookies, invalidation, LRU disk cache; `compressionMode: AUTOMATIC` serves `br` or `gzip`, preferring `br`, for GCP's compressible types between 1 KiB and 10 MiB |
| Cloud Build | `services/build` | Builds API v1 (gRPC + REST, global and regional) with Operations; steps run in order or by `waitFor` as containers sharing `/workspace`, with `script`, `allowFailure`/`allowExitCodes` and volumes; `timeout` and `queueTtl` on the Emulator clock; `build.concurrency` (default 4) Builds at once; sources from Cloud Storage (`storageSource`, as `gcloud builds submit` uploads it) or a public Git URL (`gitSource`); step logs written as they run to `log-BUILD_ID.txt` in the Build's `logsBucket`; steps run as the Build's `serviceAccount` (the Compute Engine default without one; naming one needs `iam.serviceAccounts.actAs`) and reach the Instance by real hostname through the Build agent, with the metadata server, the Instance CA trusted and an Artifact Registry proxy; substitutions (`substitutionOption`, `dynamicSubstitutions`) and `availableSecrets.secretManager`; Build triggers (global and regional) run by `triggers.run`, Pub/Sub messages (`pubsubConfig`) and webhooks (`webhookConfig`), with SCM events Recorded; worker pools Recorded |
| Certificate Manager, Network Security | `services/certs` | Certificates (self-managed and managed via the local CA), maps, trust configs, DNS authorizations; backend authentication configs, server TLS policies |

## Development

Builds and tests run through [just](https://github.com/casey/just#installation) (1.56.0 or
later), on macOS, Linux and Windows:

```sh
just          # lists the recipes
just doctor   # checks the tools they need (Go, git, Node.js and pnpm, a container runtime, ...)
```

`just doctor` fails when a required tool (just, Go, git) is missing or too old, and warns about
optional ones, naming the recipes each one blocks and how to install it. It checks the tools for
building and testing groundfog; `groundfog doctor` checks a host for running it.

The Go tests run alongside your own `groundfog` Instance, so there is no need to stop it before
`just test`.

Renovate keeps dependencies current (`renovate.json`, ADR 0082). Each Monday it opens one PR per
ecosystem for patch and minor updates. Majors wait on its Dependency Dashboard issue until approved
there, and nothing merges itself. Two kinds of pin stay manual: Product images, which a Product
image refresh moves (ADR 0084; runbook in [docs/product-images.md](docs/product-images.md)),
and the checksum-pinned tools (Helm, crane, ko, the Auth Proxy, Sonobuoy, OpenTofu), whose new
versions the dashboard only lists. A file that starts using one of the helper images, such as
`busybox`, goes into that image's list in `renovate.json`. `just test` names any file that is
missing from it.

## Quick start

```sh
just build
bin/groundfog start --detach --services gcs,pubsub --seed seed.yaml
eval "$(bin/groundfog env)"       # STORAGE_EMULATOR_HOST, PUBSUB_EMULATOR_HOST, GCE_METADATA_HOST, …
bin/groundfog status
bin/groundfog tofu-provider --project my-project   # provider "google" block with Endpoint overrides
                                                # (--beta adds a "google-beta" block)
bin/groundfog console              # the Web console in the default browser
bin/groundfog stop
```

Other commands: `wait --for KIND=TARGET` (see [Waiting for resources](#waiting-for-resources)),
`reset`, `logs [service] [--requests]`, `time show|advance 24h|reset`, `hosts`,
`fault add|list|enable|disable|clear`, `snapshot save|restore|list|delete`, `export` (the
resources as a seed file), `doctor`, `prune`, `version`, `admin openapi` (the OpenAPI document of the
`/_emu/v1/` admin API, also served at `/_emu/v1/openapi.yaml`), and `admin token`.

`groundfog time advance` moves the emulator clock ahead of real time and runs what that sets off
(lifecycle rules, TTLs, retention). `groundfog time show` prints the clock and its offset without moving
it. `groundfog time reset`, and `groundfog reset` too, set the offset back to zero. That only moves the
clock: what an advance set off stays done, and undoing it is what `snapshot restore` is for. A
clock left ahead makes V4 signed URLs made with the real time fail as `ExpiredToken` once the
offset passes their TTL.

`groundfog status --ready` exits non-zero, and says why, until every Service is ready. It also fails, naming
them, while Managed containers that something other than the Instance stopped or restarted (a restart
of the container runtime, `docker stop` or `docker restart`) are down or have lost their setup: stop and
start the Instance to bring them back.

`groundfog stop` succeeds only once the Instance's process has exited and `stop` has confirmed it, so
nothing will write to its data directory again and a script can delete or reuse it. It waits for the
process of the Instance it reached, not the one in `groundfog.pid`, which a crash can leave behind, and
it never kills the process. A Containerized Instance, or any Instance in a container with its own PID
namespace, has a process the host cannot watch: `stop` still asks it to shut down, then exits non-zero
and says the exit is unconfirmed. To know it has exited, wait for its container (`docker wait`).

### Running one command

`groundfog run` does the whole `start --detach`, `eval "$(groundfog env)"`, command, `stop` sequence in one
step, and tears down even when the command fails or is interrupted:

```sh
bin/groundfog run --services gcs,pubsub --seed seed.yaml -- go test ./...
```

`run` hosts the Instance in its own process, as `groundfog start` without `--detach` does, so if `run` is
killed the Instance goes with it. It takes every `start` flag, with two other defaults: the Instance is
Ephemeral (`--ephemeral=false` keeps a Persistent Instance's state), and it logs at `warn`
(`--log-level=info` for the usual level), to stderr. It refuses to start while an Instance with the same
name is running.

The command starts once the Instance is ready, Seeding included. Its environment is the caller's plus the
variables `groundfog env` prints, which win; `--trust` and `--no-universe` mean what they mean for `env`.
Ctrl+C and SIGTERM go to the command, and the Instance, with its Managed containers, is torn down once
the command has exited. `run` exits with the command's code, or 128+*n* on Unix when signal *n* killed it
(a teardown that fails is only a warning). It exits 1 without running the command when there is no
command after `--`, the command can't be found, the Instance fails to start, or it isn't ready within
`--wait-timeout`. To wait for resources too, the command can call `groundfog wait`.

### Waiting for resources

`groundfog wait` blocks until every Wait condition given with `--for` holds, so a script does not have to
poll `gcloud` in a loop:

```sh
bin/groundfog wait --for gke/cluster=my-project/us-central1-a/c1 \
                --for lb/health=my-project/global/api --timeout 5m
```

A Wait condition is `KIND=PROJECT/LOCATION/NAME`:

| Kind | LOCATION | Met when | Fails when |
|---|---|---|---|
| `gke/cluster` | the cluster's zone or region | its status is `RUNNING` | its status is `ERROR` or `STOPPING` |
| `lb/health` | `global` or the backend service's region | every backend group has at least one `HEALTHY` endpoint, as `backendServices.getHealth` reports it | — |

A resource that does not exist yet keeps `wait` waiting, since another process may still be creating it,
and a backend service with no backends has not met `lb/health`. `wait` exits 0 once all of them are
met. It exits 1 straight away when one fails or no Instance is running, and once `--timeout` (default
`120s`) passes. When it fails, it names each Wait condition not met, and why, on stderr. A malformed
`--for`, or an unknown kind, is a usage error. `wait` asks the Admin API (`GET
/_emu/v1/conditions?for=...`), which is not subject to IAM.

### State snapshots

`groundfog snapshot save NAME` saves all of a running Instance's state, and `snapshot restore NAME`
puts it back, undoing everything done since. A snapshot holds the control-plane store, GCS and
Artifact Registry blobs, and a `pg_dumpall` of every Cloud SQL instance with its backup files.
`snapshot list` and `snapshot delete NAME` manage them. Snapshots live in the instance dir under
`snapshots/`, beside the data directory, so an Ephemeral Instance's snapshots outlive it and a
later Instance of the same name restores them. That makes a snapshot a fast test fixture:

```sh
groundfog start --detach --seed fixtures.yaml && groundfog snapshot save clean
# ... run a test ...
groundfog snapshot restore clean   # instead of re-seeding
```

Saving needs a quiet Instance: it fails while a Service is still starting, an Operation is
running, a Cloud SQL instance is stopped, or clients keep changing state during the save. Image
pulls through the GKE nodes' registry mirror only fill a cache, so they don't stop a save.
Restoring keeps configuration, Fault rules and the Emulator clock, with any offset `time advance`
put on it.
A RUNNING GKE cluster keeps its Kubernetes objects and its cluster CA: its k3s datastore is
saved, and its nodes rejoin and pull their images again. PersistentVolume contents are not saved,
so volumes come back empty, and a cluster that is not RUNNING at save time comes back with a fresh
data plane.

### Windows

Download `groundfog-windows-amd64.exe` or `groundfog-windows-arm64.exe` from a
[release](https://github.com/groundfog-dev/groundfog/releases), check it against `SHA256SUMS`
(`certutil -hashfile groundfog-windows-amd64.exe SHA256`), and rename it to `groundfog.exe` somewhere
on `PATH`. No installer, zip or administrator rights are needed.

`groundfog.exe` runs every Service natively, Cloud SQL, GKE, Cloud NAT and Cloud Build included,
with Docker Desktop or Podman machine in Linux-containers mode as its container runtime
(ADR 0015). As on macOS, that runtime is a VM runtime: the emulator reaches its containers
through the VM relay, and you never install or enter a WSL2 distribution yourself. Without a
runtime, or with one serving Windows containers, the default Service list skips the Runtime
Services and logs why. Host mode is Linux-only and fails at start.

Windows has no privileged ports, so a forwarding rule binds its own port directly. A port in one
of Windows' excluded port ranges, which Hyper-V, WSL and others reserve, can't be bound at all: a
forwarding rule on one fails, pointing at `netsh int ipv4 show excludedportrange protocol=tcp`,
and `groundfog doctor` lists the ports that fall in a range.

Running the Linux binary inside a WSL2 distribution also works: to the emulator, that is Linux.

State lives under `%LOCALAPPDATA%\groundfog\<instance>` unless `XDG_STATE_HOME` or `--data-dir`
says otherwise. Windows doesn't enforce file modes such as 0600, so the per-user ACL on that
directory protects the CA key and the admin token.

`groundfog env` prints bash by default, so from Git Bash run `eval "$(groundfog env)"`. From
PowerShell, ask for PowerShell syntax (`pwsh` works too):

```powershell
groundfog env --shell powershell | Out-String | Invoke-Expression
```

Windows PowerShell 5.1 reads a program's output in the console's OEM code page, so if a path
such as your profile folder has non-ASCII characters, run
`[Console]::OutputEncoding = [Text.Encoding]::UTF8` first. PowerShell 7 already reads UTF-8.

### Binding beyond loopback

`--bind` (e.g. `0.0.0.0`) exposes every listener beyond this host, with a warning, and is
refused with IAM `off` unless `--i-understand-this-is-insecure` is passed. The admin API
(`/_emu/`) and the Web console then need an admin token (`docs/adr/0006-admin-token-guards-admin-api.md`):
a random one per start, or `GROUNDFOG_ADMIN_TOKEN` (at least 32 characters). `groundfog start`
prints the console URL with the token on stderr, and opening it swaps the token for a cookie;
scripts send it in the `X-Groundfog-Admin-Token` header. `groundfog` commands on the same host
read it from the instance directory, `groundfog admin token` prints it, and `groundfog env`
exports it as `GROUNDFOG_ADMIN_TOKEN`. `GET /_emu/v1/health` and `/ready` stay open for probes,
and the public GCP APIs are governed by IAM as usual.

### Web console

The API gateway serves the Web console at `http://127.0.0.1:4562/console/`; `groundfog console`
opens it. It calls only the public APIs and the admin API, and works offline. It acts as
the default principal until you pick another user or service account in the header's
principal switcher, so the views show what IAM allows that principal (try it with
`--iam-mode enforce`). The choice is kept per browser and is not part of a shared link. `--console=false` turns it off; under `CI=true` a `groundfog` command leaves it off unless `--console`
is passed. `just build` builds it when
`pnpm` is on PATH (Node.js 26); without it the binary serves a "console not built" page.
It works behind an authenticating reverse proxy on the same origin, such as oauth2-proxy, since
its requests carry the proxy's session cookie; the API gateway drops cookies from public API
requests (`docs/adr/0052-the-api-gateway-drops-cookies-from-public-api-requests.md`). A proxy on
another origin is not supported.
It reaches GKE clusters' Kubernetes objects and pod logs through the Connect gateway
(`/connectgateway/v1/projects/P/locations/L/gkeMemberships/CLUSTER/...`, see
`docs/adr/0002-kubernetes-api-through-connect-gateway.md`), which `kubectl` can use too.
Its Cloud SQL query runner uses `instances.executeSql` (the Data API), so an instance needs
`settings.dataApiAccess` set to `ALLOW_DATA_API`; statements run read-only unless unticked.
Unlike Cloud SQL, the emulator lets `executeSql` name a built-in user without a password.
Its Load Balancer view reads each forwarding rule's local listener from
`GET /_emu/v1/lb/listeners`, and "test a URL" asks `POST /_emu/v1/lb/route` which route and
backend of a URL map would serve a host, path and headers, without sending the request.
Its traffic tab (`/console/lb/traffic`, filtered by `?host=` and `?path=`) traces each request
live from the request log, whose `lb` entries carry the matched route, backend, network endpoint, cache
status and backend latency; it shows the newest 500 that match.
Its Cloud CDN view treats a backend service or bucket with `enableCdn` as an origin: adding,
editing and removing one patches its `cdnPolicy` and `enableCdn`, and invalidation is
`urlMaps.invalidateCache`. Each origin's cached entries and hit ratio come from
`GET /_emu/v1/cdn` and `GET /_emu/v1/cdn/entries`, and "Purge all" is `POST /_emu/v1/cdn/purge`;
hit and miss totals survive a purge and are cleared by `groundfog reset`.
Its Artifact Registry view lists repositories in every location by asking each one in turn, as
the API lists one location at a time. Deleting a digest deletes the tags on it too
(`versions.delete` with `force`). Pull commands name `LOCATION-docker.pkg.dev` when Host mode is
ready and the registry port (`127.0.0.1:4561/LOCATION-docker.pkg.dev/...`) otherwise.
Its Cloud DNS view edits record sets only through `changes.create` (an edit deletes and re-adds
the record set in one change), and deleting a zone first deletes its record sets in one change.
Its query box asks `GET /_emu/v1/dns/query?name=N&type=T[&network=projects/P/global/networks/V]`,
which sends the query to the Instance's DNS server, from the host or as a client on that VPC
network, so private zones answer only on the networks they are bound to.
Its Cloud NAT view edits a NAT gateway by patching its router's `nats[]` with the whole list;
port usage is `routers.getNatMappingInfo`. Its translation log (`/console/nat/translations`,
filtered by `?src=`, `?dst=` and `?outcome=`) reads the request log's `nat` entries, which carry
each connection's source, destination, workload and NAT IP and port. The offline sink switch is
`GET`/`PUT /_emu/v1/nat/sink`; it lasts until the Instance stops.
Its IAM view edits the policy of a Project, service account, bucket, topic, subscription, AR
repository, secret, subnetwork or TLS policy through that resource's own `setIamPolicy`, carrying
the etag it read. Its policy simulator gets a token for the chosen Principal from the OAuth2
refresh token grant (the emulator takes `user:EMAIL` or `serviceAccount:EMAIL` as the refresh
token; under `enforce` a Workload caller is refused the grant with `invalid_grant`, ADR 0092), calls the resource's `testIamPermissions` with it and revokes it. The IAM enforcement
level is switched with `PUT /_emu/v1/iam/enforcement` until the Instance stops. Its audit view
(`/console/iam/audit`, filtered by `?q=` and `?status=missing|granted`) lists
`GET /_emu/v1/iam/denials`: every call IAM found the caller lacking a permission for, once per
Principal, permission and resource, with the smallest predefined role that grants it and the
Project owning the resource. Grant binds that role on that Project through its `setIamPolicy`.
A call an IAM v2 deny policy refused is listed separately, naming the policy (`denyPolicy`) and
no role, since no grant overrides a deny.
The log lives in memory until the Instance stops or is reset; `DELETE /_emu/v1/iam/denials`
clears it.
Its Fault rules view (`/console/faults`, filtered by `?service=` and `?q=`) lists
`GET /_emu/v1/faults` with each rule's hit count, adds rules with `POST /_emu/v1/faults`, and
enables or disables one with `PATCH /_emu/v1/faults/ID` and `{"disabled": true|false}`, as
`groundfog fault enable|disable ID` do. A disabled rule keeps its hit count and does not fire; a
seed file's rule may start with `disabled: true`.
Its Request log view (`/console/requests`, filtered by `?service=`, `?method=`, `?principal=`,
`?status=` and `?resource=`) tails `GET /_emu/v1/requests` live, newest first, and keeps up to
100,000 rows in the browser. A status filter is a number (`404`), a class (`5xx`) or a code name
(`NOT_FOUND`). Expanding an entry reads `GET /_emu/v1/requests/ID`, which adds the request and
response bodies. The Instance keeps the first 16 KiB of each API call's bodies, and a unary gRPC
message as protojson, for as long as the entry stays among the last 2,000 it logs.
Its State view (`/console/state`) saves, restores and deletes State snapshots, resets the
Instance, applies a seed file chosen or pasted into it (`POST /_emu/v1/seed` with the YAML as
the body; it may name no files, so give file content inline or apply the seed by path), and downloads the Instance's
resources as a seed file (`GET /_emu/v1/seed`, as `groundfog export` prints). An exported seed file
holds Projects, each Service's resources and the Fault rules, with GCS object content inline;
server-assigned fields and data plane contents (Postgres rows, Kubernetes objects, Pub/Sub
messages) are left out.

### Service endpoints

All Control plane APIs are served by the API gateway (default `127.0.0.1:4562`), under
`/<api>/` (for example `/pubsub/v1/…`, `/iam/v1/…`) and at their native root paths where
unambiguous (`/storage/v1/`, `/dns/v1/`, `/compute/v1/`, `/sql/v1beta4/`). Per-Service ports:
GCS 4443, Pub/Sub 8085, registry 4561, DNS 5353 (UDP+TCP), metadata 8988, Cloud SQL host ports
54320+. With `--bind 127.0.0.1` or `localhost` (the default), each of these TCP listeners, the API
gateway's and the Google front end's also listen on `[::1]` at the same port, so a client that
resolves `localhost` to `::1` reaches the Instance and not another process holding the port on all
interfaces (macOS's AirPlay Receiver holds 5000 and 7000). The default ports stay clear of
LocalStack's (4510–4559 and 4566), and `groundfog doctor` names LocalStack when a port moved into that
range is held. `groundfog env` also exports `KUBECONFIG` for GKE clusters: it always names the Admin
kubeconfig in the data directory, whether or not a cluster runs, so its being set doesn't mean a
cluster exists (ADR 0086); `kubectl config get-contexts -o name` prints one context per running
cluster. `--port name=0` picks a free port for one listener and a bare `--port 0` for all of them
(LB and Cloud SQL host ports included); `--port-range 20000-20999` draws those free ports from a
range. The choices are written to `<data-dir>/endpoints.json` and printed by `groundfog env`.

Each load balancer forwarding rule's host listener is printed as
`GROUNDFOG_LB_<PROJECT>_<REGION|GLOBAL>_<NAME>` (for example `GROUNDFOG_LB_MY_PROJ_GLOBAL_WEB`), and
also as `GROUNDFOG_LB_<NAME>` while the name is unique across all projects and scopes (ADR 0013).
When a second rule takes the name, say a regional `web` beside a global one, `GROUNDFOG_LB_WEB` is
not printed rather than pointing at either rule; it comes back once only one rule has the name.
Two rules whose qualified variables come out the same (`-` and `/` both become `_`) print neither.
The emulator logs a warning when a variable is withheld, and `groundfog doctor` lists it.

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

To manage GKE clusters and push images from another machine (say, Argo CD and BuildKit in
another cluster on the LAN), pass `--gke-bind <address>` and `--ar-bind <address>` (both
repeatable; `gkeBind` / `GROUNDFOG_GKE_BIND`, `arBind` / `GROUNDFOG_AR_BIND`). As with `--lb-bind`,
the admin API and every other listener stay on `--bind`, and neither flag needs
`--i-understand-this-is-insecure` (`docs/adr/0011-lan-binding-requires-credentials.md`).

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
  (`docs/adr/0030-sql-bind-relay-tells-the-sidecar-agent-the-lan-callers-address.md`).
- Port 3307 on the address serves the Cloud SQL Auth Proxy and the connectors for every
  instance. They all dial `<address>:3307`, so it routes each connection by the TLS server name
  they send, the instance's `dnsName` (`<id>.<region>.sql.goog.`, which its server certificate
  names; `docs/adr/0028-connectors-reach-every-instance-on-a-lan-address-by-its-dnsname.md`). A connector that sends none reaches the address's only instance, if it has just one.
- A caller that arrives through the LAN, through `--gfe-bind` or at a `--bind` or `--sql-bind`
  address beyond loopback, is told `<address>` as the instance's only `ipAddresses` entry
  (`PRIMARY`), and no address for an instance with no public IP. Callers on the emulator's
  machine still see the instance's own addresses. With `--gfe-bind` too, the Auth Proxy on another
  machine works with an access token the Instance issued, for example
  `cloud-sql-proxy --token <token> <connection name>` with `sqladmin.googleapis.com` pointed at
  the `--gfe-bind` address.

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
`groundfog doctor` checks which applies. Nothing else is exposed (`docs/adr/0021-google-front-end-on-the-lan.md`):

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

### Linked Instances

A team can share one long-lived Instance on an office machine while each member keeps their own on a
laptop. Two Instances first pair, after which each accepts the other over a link
(`docs/adr/0027-instances-delegate-whole-projects-to-paired-instances.md`). Pairing is approved on
both sides, because it gives the other machine the authority to assert Principals.

The Instance that accepts Pairing requests, the office one here, passes `--link-bind <address>`
(repeatable; `linkBind` / `GROUNDFOG_LINK_BIND`). It then serves the link protocol on
`<address>:4511` (`--port link=N` for another port) over mutual TLS: each side presents a
certificate from its own Instance CA. Nothing else is served there, and every request but a
Pairing request needs a Pairing, so `--link-bind` needs no `--i-understand-this-is-insecure`.
`groundfog status` lists the addresses as `link`.

```sh
# on the laptop: shows the office Instance's name, Instance ID and CA fingerprint, and asks to go on
groundfog link pair 192.168.1.20
# on the office machine: shows the laptop's request, with its own fingerprint, and asks to approve it
groundfog link requests
groundfog link approve            # or: groundfog link approve <request> / groundfog link reject <request>
```

`link pair` waits up to 5 minutes for the approval; an Instance keeps at most 16 Pairing requests
waiting, and refuses more until one is decided. A newer request from the same Instance replaces its
older one, which is refused as superseded. Compare the fingerprints with the other
machine's owner before approving; `--yes` skips the questions, for scripts. Once approved, each side
pins the other's Instance CA, and names the link after the other Instance (`--name` for another
name, which is needed when two links would share one). The Admin API serves the same steps under
`/_emu/v1/links`, for the Web console.

- `groundfog link list` lists the links. `groundfog link unpair <name>` removes one; that side stops
  accepting the other at once. Unpair it on the other side too.
- An Instance that is not paired, or whose Instance CA no longer matches the one pinned, is refused,
  and the error says which. `groundfog ca rotate` therefore breaks an Instance's links, and both sides
  report it, naming the link. A side calls a link broken only on what it saw itself: its own CA was
  rotated, or dialling the other Instance found another CA, which `link list` keeps showing, across
  restarts, until a dial finds the pinned CA again. A refused connection that only claims to be the
  other Instance, with another CA, is a warning on the link instead, since anyone could claim it; on
  a link the other side only connects in on, that warning is all this side can see of a rotation.
  Pairing again replaces the old link; the request then warns which link it replaces, so that a
  stranger claiming that Instance's ID is not approved by mistake.
- If `link pair` loses its connection just as the other side approves, only the other side keeps
  the link. Run `groundfog link pair` again: the other side answers at once, since it is already
  paired.
- Instances negotiate a link protocol version. One with no version in common is refused, at Pairing
  and on connect, with an error naming both versions. This release speaks version 2, which added
  the Load balancing frontends of Delegated Projects, so an Instance from before it must be upgraded
  too.
- Links are configuration, kept in `<data-dir>/links.json`: Reset and State snapshots leave them
  alone, and a Persistent Instance keeps them across restarts. An Ephemeral Instance keeps them in
  memory.
- `groundfog doctor` reports each link: its state, whether the other Instance answers, and at which
  protocol version. A link whose other side has no `--link-bind` is inbound only.

#### Discovering Instances on the LAN

An Instance with `--link-bind` advertises itself over mDNS/DNS-SD as `_groundfog._tcp` on the
interfaces holding those addresses, with its Instance name, Instance ID, link protocol version and
CA fingerprint in TXT records. An Instance without `--link-bind` never advertises. On the laptop:

```sh
groundfog link discover           # NAME is <Instance name>@<host>, e.g. office@desk; --json for scripts
groundfog link pair office@desk   # or by Instance name, when only one Discovered Instance has it
```

`link discover` lists the Discovered Instances, marking those already paired and those that cannot
be paired as they are, such as one with no link protocol version in common. Two Instances with the
same Instance name on one host share a name, and only one is listed; pair the other by address.
Discovery pairs nothing: `link pair` by name still shows the other Instance's identity, refuses one
whose CA is not the one it advertised, and waits for the other side's approval. The Admin API serves the same list
at `GET /_emu/v1/links/discovered`.

Multicast usually doesn't cross container networks' bridges or CI runners' networks. List the link
addresses there with `--link-discover <host[:port]>` (repeatable; `linkDiscover` /
`GROUNDFOG_LINK_DISCOVER`): `link discover` asks each who it is and lists it too, or says why it cannot.

mDNS shares port 5353 with the `dns` Service's default port and with the OS's mDNS daemon
(avahi-daemon, mDNSResponder, Windows' DNS Client). Advertising binds the mDNS group address with
`SO_REUSEADDR`/`SO_REUSEPORT` (the wildcard on Windows), so it never receives the unicast queries
Host mode's DNS forwarding sends the `dns` Service; browsing queries from an ephemeral port and binds
nothing on 5353. If the Instance cannot advertise, it logs why and is still paired by address.

On macOS, Local Network privacy refuses multicast to a process the user hasn't allowed: the first
`link discover` or `start --link-bind` may ask, and a refusal shows as "no route to host". Allow the
app running groundfog, such as the terminal, under System Settings > Privacy & Security > Local Network.

#### Shared and Delegated Projects

Once paired, the office Instance shares Projects and the laptop delegates them. From then on the
laptop forwards every request naming a Delegated Project over the link, REST and gRPC, whatever
the Service, so `gcloud`, OpenTofu and SDK clients configured against the laptop work on the
office's Projects too:

```sh
# on the office machine: share with every paired Instance, including later ones, or with one: --with laptop
groundfog link share team-shared
# on the laptop: the link must share it, and the laptop must not have a Project of that name
groundfog link delegate team-shared --to office
```

- The laptop authenticates the caller, at its own IAM enforcement level, and asserts their
  Principal over the link; a caller with no credentials is the laptop's Default principal. The
  office checks IAM at its own level, as that Principal. A PERMISSION_DENIED from the office names
  the Principal the laptop asserted.
- A request names a Project by `projects/P` (an ID or number) in its REST path or in a gRPC request
  message's resource names (gzip-compressed or not), or, for the bucket collection
  (`gcloud storage buckets list`), by its `project` parameter, or for an XML API bucket by its
  `x-goog-project-id`. A request naming Projects that are not all delegated to one link, such as
  a local subscription to a delegated topic, fails with FAILED_PRECONDITION, since no one Instance
  holds both.
- Requests that name no Project are routed by what owns them:
  - **Buckets.** The office tells the laptop which buckets its Shared Projects own, and keeps that
    list current. A request on a bucket the laptop doesn't have goes to the office if the bucket is
    in a Delegated Project. That covers the JSON API, uploads (resumable ones included), downloads,
    the XML API and signed URLs, but not batches, which the laptop always serves. The laptop learns
    the list when it connects to the office, and `groundfog link delegate` fetches it before it
    returns. Bucket names are global across the link: creating a bucket whose name the other side
    already holds fails with 409. Only the laptop checks this, and only against buckets in Projects
    shared with it, so the office can still create a name the laptop holds, and the laptop's own
    bucket then wins for requests through the laptop.
  - **Service accounts.** A service account under `projects/-` (`generateAccessToken`, `signBlob`,
    key creation) and the token endpoint's JWT-bearer grant are routed by the Project in the
    account's email. When a caller presents an access token the office issued, for a service
    account of a Project it shares with the laptop, the laptop asks the office whose it is and
    asserts that service account.
  - **Merged lists.** Resource Manager's Project lists (`gcloud projects list`) and REST lists under
    `projects/-` go to the laptop and to every link it delegates to. Each office answers with the
    items of the Projects it shares, the laptop keeps those it delegates, and it pages through the
    answers as one list, one Instance after another. If any office is unreachable, the whole list
    fails with UNAVAILABLE. gRPC lists, and Resource Manager's v3 `projects.list` by parent, which
    the emulator does not serve, are not merged.
- The office serves a forwarded request only if every Project it names is shared with that link,
  and never serves its Admin API or Web console over a link.
- Over a link, the office reports the Data plane addresses of its LAN listeners, which the
  laptop's machine can reach, rather than its loopback addresses: the `--link-bind` address the
  request came in on when a listener serves it, otherwise the first one. Clients then connect to the
  office directly, with the same credential checks as any LAN client. A GKE cluster's `endpoint` names its
  `--gke-bind` address, so `gcloud container clusters get-credentials` through the laptop writes
  a kubeconfig for the office. Without `--gke-bind`, the endpoint is empty and the cluster's `statusMessage` names the flag. Artifact Registry's `registryUri` and
  image URIs put the `--ar-bind` address in front of the pkg.dev name
  (`<address>:<port>/us-central1-docker.pkg.dev/<project>/<repository>`), which pulls and pushes
  as is; without `--ar-bind`, they keep the pkg.dev name. Cloud SQL reports the `--sql-bind`
  address, or no address without it, and then refuses the connectors' settings with a message
  naming `--sql-bind`. A key created through a real Google hostname names
  Google's endpoints (ADR 0021). A forwarding rule keeps its Declared address for every
  caller (ADR 0027), and a LoadBalancer Service's ingress lists the office's `--lb-bind`
  addresses it serves after its own. A client reaching the office through `--gfe-bind`, or at a
  `--bind` address beyond loopback, is told the same `--gke-bind` and `--sql-bind` addresses.
- The laptop's `groundfog env` names the office's Load balancing frontends for its Delegated
  Projects, forwarding rules and LoadBalancer Services, at the `--lb-bind` address the office tells
  the laptop (the one on the `--link-bind` address it asked on, else the first) and the rule's or
  Service's port: `GROUNDFOG_LB_<PROJECT>_<REGION|GLOBAL>_<NAME>` and `GROUNDFOG_GKE_*` as usual. The
  usual names apply across both Instances together: `GROUNDFOG_LB_<NAME>` is printed only while the
  name is unique on both, and a variable both would print, such as `GROUNDFOG_GKE_*` for a cluster
  name each has, is withheld. A Load balancing frontend with no `--lb-bind` address on the office
  (no `--lb-bind`, or another Load balancing frontend holds the address) gets no variable, never a loopback or
  Declared address, and `groundfog env` says why on stderr, as it does when the office is
  unreachable, so `eval "$(groundfog env)"` keeps working. While the office is unreachable, no
  `GROUNDFOG_LB_<NAME>` is printed at all, since the office's rules might share the name; the
  qualified variables and the laptop's `GROUNDFOG_GKE_*` stay, and stderr warns that one of those may
  collide with an office Service. `groundfog status` lists them under
  `linked load balancing frontends`, by link (Admin API: `GET /_emu/v1/links/lb-frontends`). Only
  Projects delegated to the laptop are listed.
- The laptop holds no state for a Delegated Project: a reference to it never creates it there,
  and under `--strict-projects` it counts as existing, since its requests are forwarded. Anything
  that would still create state for it on the laptop, such as a request naming it only in its
  body, or a seed, fails with FAILED_PRECONDITION naming the link. A Project the laptop already
  has, or shares, cannot be delegated, so local state is never shadowed or merged.
- While the office is unreachable, requests for its Delegated Projects fail with UNAVAILABLE,
  naming the link; the laptop stays ready.
- The laptop's Reset and State snapshots act on its local Projects only, and the Delegated
  Projects' resources stay on the office. Shares and Delegations are configuration in `links.json`,
  like the links: they survive Reset. Unpairing a link drops the Shares with it and the Delegations
  to it.
- The laptop's Request log records each forwarded request, marked with the link it went over
  (`delegated` in the Admin API), and its fault rules still match it. Forwarded requests do not
  move the laptop's deterministic clock.
- `groundfog link unshare <project>` (or `--with <link>`) and `groundfog link undelegate <project>` undo
  them, and `groundfog link list` lists the Shared and Delegated Projects. A Project unshared while
  still delegated fails with PERMISSION_DENIED until the laptop undelegates it. An Instance never
  delegates a Project it shares, nor shares one it delegates. The Admin API serves them under
  `/_emu/v1/links/shares` and `/_emu/v1/links/delegations`.

### External emulators

Firestore, Datastore, Spanner and Bigtable are not emulated, but Google ships emulators for them.
`--external <api>=<host:port>` (repeatable; `external` / `GROUNDFOG_EXTERNAL`, e.g.
`firestore=localhost:8080,spanner=localhost:9010`) makes the API gateway forward that API to such
an External emulator, or to any server speaking the API's wire format, so clients use one address
and Host mode covers the API too (`docs/adr/0027-instances-delegate-whole-projects-to-paired-instances.md`).
The key is the API name, the first label of its `googleapis.com` host. An API that a running
Service serves can't be delegated: `--external storage=…` fails at start because `gcs` serves it,
while `--external pubsub=…` works with `--services` leaving out `pubsub`.

```sh
gcloud emulators firestore start --host-port=localhost:8080 &
docker run -d -p 9010:9010 gcr.io/cloud-spanner-emulator/emulator
groundfog start --external firestore=localhost:8080 --external spanner=localhost:9010
eval "$(groundfog env)"
```

Or let the Instance run Google's emulator itself: `--external <api>=managed` (e.g.
`GROUNDFOG_EXTERNAL=firestore=managed,spanner=managed`) starts it as a Managed emulator, a container
the Instance owns, for `firestore`, `datastore`, `spanner` or `bigtable`, and no other API
(`docs/adr/0029-instances-run-googles-emulators-as-managed-emulators.md`).

```sh
groundfog start --external firestore=managed --external spanner=managed
eval "$(groundfog env)"
```

- Firestore and Bigtable run from Google's `gcr.io/google.com/cloudsdktool/google-cloud-cli`
  image at a pinned `-emulators` tag, Datastore runs the Firestore emulator in Datastore mode
  from the same image, and Spanner runs from `gcr.io/cloud-spanner-emulator/emulator` at a
  pinned tag. Each API gets its own container. The first start pulls the images: the
  `google-cloud-cli` emulators image is over 1 GB, and the Instance is not ready until the pull
  is done and each emulator accepts connections. `/_emu/v1/ready` names the one it waits for
  (`managed-emulator/firestore`).
- A Managed emulator has no address on the host or the LAN: clients reach it only through the API
  gateway, exactly as an External emulator configured by address, with no IAM check. Spanner's
  REST requests go to its emulator's REST port.
- **Firestore's and Datastore's data survives a clean stop; Spanner's and Bigtable's does not.**
  When a Persistent Instance stops cleanly, it exports each Firestore and Datastore database its
  clients used into its data directory, and imports them when it starts again, before it is
  ready; State snapshots hold that data too
  (`docs/adr/0036-firestore-and-datastore-managed-emulators-keep-their-data.md`). If the
  export fails, for example because the container was stopped behind the Instance's back, the
  data saved at the stop before is kept and anything written since is lost. Spanner's and
  Bigtable's emulators are in memory only: a Persistent Instance loses their data on every stop
  and logs which ones at start, and State snapshots don't hold it. Reset clears every Managed
  emulator's data, saved data included.
- It needs a container runtime. With none, the Instance still starts and is ready, and the API
  answers UNAVAILABLE saying the runtime is missing, as `groundfog doctor` does. One that the runtime
  stops or restarts behind the Instance's back is a Disrupted container. In Go tests,
  `emutest.WithExternal("firestore", "managed")` does the same as the flag.

- gRPC, streaming included, goes through as it comes, for the API's `google.<api>.*` services
  and for `google.longrunning` calls naming one of its Operations (a Spanner database's, say).
  REST goes through under `/<api>/` on the API gateway, with the prefix taken off, and Firestore's
  and Datastore's REST paths also at the gateway's root, where their clients send them to
  `FIRESTORE_EMULATOR_HOST` and `DATASTORE_EMULATOR_HOST`. The External emulator must serve REST
  on the same address for REST clients: Spanner's emulator serves REST on a port of its own, so
  delegate it for gRPC clients.
- `groundfog env` points `FIRESTORE_EMULATOR_HOST`, `DATASTORE_EMULATOR_HOST`,
  `SPANNER_EMULATOR_HOST`, `BIGTABLE_EMULATOR_HOST` or `PUBSUB_EMULATOR_HOST` at the API gateway
  for the APIs delegated. In Go tests, `emutest.WithExternal("firestore", addr)` does the same as
  the flag.
- In Host mode, and on `--gfe-bind`, the Google front end also serves the API's real hostnames
  (`firestore.googleapis.com`; for Bigtable also `bigtableadmin.googleapis.com`), so clients
  need no Endpoint override. On `--gfe-bind` a request still needs credentials the Instance
  issued before it is forwarded.
- No IAM check is made for a Delegated API and the emulator claims no Fidelity for it: whatever
  the External emulator does is what clients get. Reset, State snapshots, Fault injection and
  the Request log leave Delegated APIs out, except that Reset clears a Managed emulator's data.
- An External emulator that can't be reached answers UNAVAILABLE, naming the API and its
  address. The Instance stays ready without one configured by address. `groundfog doctor` reports each External emulator,
  and so do the Web console's dashboard and `GET /_emu/v1/external`.

#### BigQuery: partial (delegated)

groundfog doesn't emulate BigQuery and Google ships no BigQuery emulator. The community
[goccy/bigquery-emulator](https://github.com/goccy/bigquery-emulator) (MIT) can be delegated to
by address, and part of the API works through the API gateway. groundfog doesn't reimplement
BigQuery: query semantics and limits are that project's, and it can't be a Managed emulator.

```sh
docker run -d -p 9050:9050 ghcr.io/goccy/bigquery-emulator:0.8.1 --project=my-project
groundfog start --external bigquery=localhost:9050
eval "$(groundfog env)"
curl -so bigquery.json "http://$GROUNDFOG_GATEWAY/bigquery/\$discovery/rest?version=v2"
bq --api="http://$GROUNDFOG_GATEWAY/bigquery" --discovery_file=bigquery.json --project_id=my-project ls
```

`bq` fetches its discovery document from the root of `--api`, so give it one with
`--discovery_file`. Client libraries take `http://$GROUNDFOG_GATEWAY/bigquery/` (with the
trailing slash) as their endpoint, e.g. `option.WithEndpoint` in Go; `groundfog env` sets no
variable for BigQuery.

Tested with goccy/bigquery-emulator 0.8.1, `bq` 2.1.42 and `cloud.google.com/go/bigquery`
v1.86.5 (2026-12):

| Operation | `bq` | Go client |
| --- | --- | --- |
| Create, get, list and delete datasets and tables | works | works |
| Streaming insert (`bq insert`, `Inserter.Put`) | works | works |
| Query (GoogleSQL, named parameters, DML) and read results | works | works |
| Read table data (`bq head`, `Table.Read`) | works | works |
| List jobs | works | not tested |
| Load a local file (`bq load`, `LoaderFrom`) | fails | fails |
| Storage Read and Write APIs (gRPC) | not routed | not routed |

- Loading a local file fails. Upload requests go to `/upload/bigquery/v2/…` at the API gateway's
  root, outside `/bigquery/`, and `bq`'s resumable upload is then sent to the address the
  emulator listens on, which its answer names.
- The Storage Read and Write APIs are gRPC services in `google.cloud.bigquery.storage`, outside
  the `google.bigquery.*` package the gateway forwards, and the emulator serves them on a port of
  its own (9060). Leave the client's Storage Read API off; queries then read results over REST.
- The emulator lists each query's result dataset in `bq ls` alongside your own datasets.

### Container runtime

Cloud SQL, GKE, Cloud NAT, Cloud Build and Managed emulators need Docker Engine (>= 24) or Podman (>= 4.9,
Docker-compatible socket). On macOS, Docker Desktop, OrbStack, Colima and Podman machine work too,
and on Windows Docker Desktop and Podman machine, in Linux-containers mode. The emulator uses
`DOCKER_HOST` first, then the Docker context (`DOCKER_CONTEXT`, or the current context in
`~/.docker/config.json`), then the first well-known endpoint that responds and serves Linux
containers: a socket, or on Windows the named pipes `//./pipe/dockerDesktopLinuxEngine`,
`//./pipe/docker_engine` and `//./pipe/podman-machine-default`, in that order. If `DOCKER_HOST` or a
context other than `default` names a runtime that doesn't respond, start fails rather than using
another one, so `groundfog` and `docker` always agree. `groundfog doctor` shows the runtime it picked
and why. Everything the emulator creates is labelled
`groundfog.instance=<id>` and `groundfog.dir=<data dir>`; containers are removed on `stop`, and with `--data-dir` the volumes
holding Postgres and Kubernetes state are kept so resources survive a restart. When a data dir
is deleted, or a run crashes and never starts again, nothing reclaims its objects: `groundfog doctor`
warns about such abandoned Instance IDs, and `groundfog prune` lists their containers, networks and
volumes and removes them once you confirm (`--yes` skips the question). An ID with a running
container is never touched, except one that only test data dirs whose test has ended hold (a
test's data dir, which it locks while it runs): `doctor` labels it "(ended test)", and `prune`
stops its `groundfog` process if one is left, removes its objects even while they run, and deletes the
dir.

GKE nodes run k3s, which needs the cpuset cgroup controller. A rootless Podman machine (the
`podman machine init` default) doesn't give containers one, so GKE needs a rootful Podman machine:
`podman machine stop && podman machine set --rootful && podman machine start`. Rootless Podman
(or Docker) on Linux needs `cpuset` delegated to the user: put `[Service]` and
`Delegate=cpu cpuset io memory pids` in `/etc/systemd/system/user@.service.d/delegate.conf`, run
`sudo systemctl daemon-reload` and log in again. On a runtime without it, `groundfog doctor` reports
the problem and cluster and node pool create fail with `FAILED_PRECONDITION`.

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
where the runtime's own `docker push` reaches it (see "Container image").

Podman sends `localhost` registries HTTPS, so on Podman machine push with
`podman push --tls-verify=false`, or add `[[registry]]` with `location = "localhost:4561"` and
`insecure = true` to `/etc/containers/registries.conf` inside the machine (`podman machine ssh`).
That goes for an Instance on the host and a Containerized Instance alike, and `groundfog doctor`
prints that step. Podman on a Linux host needs no Registry relay, rootless too, as it pushes and
pulls in the host's network namespace; there, add the `[[registry]]` entry to
`~/.config/containers/registries.conf` (rootless) or `/etc/containers/registries.conf` (rootful)
instead, and an Instance on the host prints that step.

When a subnetwork's range overlaps another network on the host, its container network runs on a
free range instead and keeps the subnetwork's addresses on a VLAN of each container's interface
(a Translated network, ADR 0004). That needs VLAN (8021q) support in the runtime's kernel, which on
macOS is the VM's kernel. Without it, only the Translated network fails, with an error naming the
runtime; give the subnetwork a range that doesn't overlap, and everything else keeps working.

| Runtime | VLAN (8021q) support |
| --- | --- |
| Docker Desktop | supported (4.100.1) |
| Colima | supported (0.10.3) |
| OrbStack | supported (2.2.5) |
| Podman machine | supported (6.1.4) |

The emulator copies a static linux groundfog binary into containers as a Sidecar agent, for the
runtime's architecture. On a linux host of that architecture it's its own executable. Otherwise
it uses `GROUNDFOG_AGENT_BINARY`, then `groundfog-linux-<arch>` next to the executable, then the copy
cached in the instance directory under `agent/<version>/linux-<arch>/`. A release build (`vX.Y.Z`)
with none of these copies it out of the published image of the same version (`ghcr.io`, then
Docker Hub) and caches it. A dev build needs `just agent` instead. A binary for the wrong
architecture fails the start with an error naming both.

Cloud NAT knobs: `natReject` / `GROUNDFOG_NAT_REJECT=true` rejects uncovered egress immediately
instead of timing out; with `--offline` (or the offline sink switched on from the Web console),
NAT-allowed egress hits a sink that records the attempt and returns `natSinkResponse`
(`GROUNDFOG_NAT_SINK_RESPONSE`, default `503:groundfog offline: egress blocked`).
Each workload a NAT serves gets a block of `minPortsPerVm` ports (default 64, 32 with dynamic
port allocation) on ports 1024-65535 of the NAT's IPs, in address order; AUTO_ONLY NATs gain IPs
as workloads join, and on MANUAL_ONLY a workload that doesn't fit gets no ports, so its egress is
dropped and `getRouterStatus` reports `minExtraNatIpsNeeded`. NAT IPs are emulated: the NAT egress
proxy translates onto the workload's port block on its own external address, reusing a port per
destination; endpoint-independent mapping caps a workload's concurrent connections at its block,
and dynamic port allocation lets it grow to `maxPortsPerVm`. Mapping info, status and NAT logs
name the NAT IP the block stands for.
`--gke-max-nodes` (`GROUNDFOG_GKE_MAX_NODES`, `gkeMaxNodes` in `groundfog.yaml`) sets the Node limit, the
most GKE nodes per Instance (default 5), Standard and Autopilot alike. A value that is not a whole
number of at least 1 stops `groundfog start` with an error. `groundfog status` shows the limit in force
(`info.gke.nodeLimit` in `groundfog status --json`).
`--gke-image-gc-free-space` (`GROUNDFOG_GKE_IMAGE_GC_FREE_SPACE`, `gkeImageGcFreeSpace` in `groundfog.yaml`)
sets how much free space GKE node image GC keeps on the Runtime disk, where the container runtime
keeps its volumes and images (default `10GiB`; a size such as `512MiB`, or a byte count; `0` turns
it off). Below it, unused node images are removed across every node of every cluster, oldest-used
first, until 5 GiB more than that is free; images in use, pinned, preloaded or newer than the pool's
`imageMinimumGcAge` stay, and a warning is logged when that is not enough. A boot disk's
`diskSizeGb` only caps its own node, and every node keeps its own copy of the same images on that
one disk (ADR 0073). Each node's kubelet evicts pods only below half the floor (5 GiB when it is
off), so the floor frees images first. A node takes those thresholds from the floor when it is
created and keeps them: a changed floor, or a newer emulator, reaches a node only when the node is
recreated, and `groundfog doctor` lists the nodes that differ.
On a VM runtime the floor also keeps that much free on the Backing volume, the host file system that
holds the Runtime disk as a file, which can fill while the Runtime disk shows plenty free. The
emulator finds it for Docker Desktop, Podman machine, Colima and OrbStack;
`--gke-image-gc-backing-path` (`GROUNDFOG_GKE_IMAGE_GC_BACKING_PATH`, `gkeImageGcBackingPath` in
`groundfog.yaml`) names any path on it instead, and must exist. A Containerized Instance can't read it.
[GKE sizing](#gke-sizing) gives the memory and CPUs the Runtime machine needs for them.
An Autopilot cluster starts with one node and adds one when a pod is Pending for lack of room,
removing a node once it has been empty for 30 s, never the last (FR-GKE-015). Each node
advertises the allocatable CPU, memory and 32 pods of the GKE shape its first pod fits
(`ek-standard-2` to `ek-standard-32`), whatever the host has, by reserving the rest for the
kubelet (ADR 0031); a host smaller than the shape advertises less. Pods selecting
`cloud.google.com/compute-class` or `cloud.google.com/gke-spot` get a node with those labels. At
the node limit, pods stay Pending with a `FailedScaleUp` event.
An Autopilot cluster applies GKE's Workload restrictions (FR-GKE-016) through admission webhooks
the emulator serves: privileged containers, `hostPath` (except read-only under `/var/log/`),
`hostNetwork`, `hostPID`, `hostIPC`, `hostPort` and capabilities beyond Autopilot's defaults
are refused with GKE Warden's message, `NET_ADMIN` only once `workloadPolicyConfig.allowNetAdmin`
is set. Google identities and service accounts of other namespaces cannot create or update
objects in `kube-system`; the admin kubeconfig, as the cluster's own `system:admin`, still can.
Pod requests are set as on clusters with bursting: 0.5 vCPU, 2 GiB memory and 1 GiB ephemeral
storage for each container or sidecar that sets none, at least 50m CPU and 52 MiB memory per
Pod, and memory or CPU raised to keep 1 to 6.5 GiB per vCPU. The response carries GKE's
`autopilot-default-resources-mutator` warning. These webhooks fail closed, as GKE's do.
`gcloud container clusters check-autopilot-compatibility` on a running Standard cluster puts its
pods outside `kube-system` that haven't finished through the same rules (FR-GKE-017). It returns
one issue per constraint, naming each pod's top-level workload as `<namespace>/<name>`:
`INCOMPATIBILITY` for what Autopilot refuses, `ADDITIONAL_CONFIG_REQUIRED` for `NET_ADMIN`, and
`PASSED_WITH_OPTIONAL_CONFIG` (`autogke-pod-resources`) for pods whose requests Autopilot would
change. A Standard cluster takes `--enable-autopilot-compatibility-auditing` and stores it. The
check doesn't wait for auditing to be on. Pods you put in `kube-system` yourself aren't checked,
though Autopilot would refuse them, because the check can't tell them from the cluster's own.
A cluster whose `monitoring_config` enables `SYSTEM_COMPONENTS` exports its node, pod and
container CPU and memory usage, requests, limits, allocatable and restarts (with the last
termination reason, e.g. `OOMKilled`) over OTLP when the Instance's environment sets
`OTEL_EXPORTER_OTLP_ENDPOINT` (or `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT`), using the standard
`OTEL_EXPORTER_OTLP_*` variables and `OTEL_METRIC_EXPORT_INTERVAL` (default 60000 ms). Names follow
the OTel Collector's `kubeletstats` and `k8s_cluster` receivers (FR-GKE-014).
A cluster whose `managed_opentelemetry_config` scope is `COLLECTION_AND_INSTRUMENTATION_COMPONENTS`
serves GKE's managed collector: pods send OTLP logs, metrics and traces to
`opentelemetry-collector.gke-managed-otel.svc.cluster.local`, on 4317 (gRPC) or 4318 (HTTP,
protobuf or JSON), as on GKE. No collector pods run: the Service is an `ExternalName` for the
node's own `metadata.google.internal`, where the node relays OTLP to the Instance (ADR 0034).
The Instance adds the cluster, namespace, pod, container (for a single-container pod), node and
owning workload that the sender didn't set, of the pod named by the resource's `k8s.pod.uid`
(in any phase), or else of the pod at the sender's address, so a `hostNetwork` pod is attributed
only by its `k8s.pod.uid`. It then forwards each signal to the same OTLP endpoint as the system
metrics. A signal's own `OTEL_EXPORTER_OTLP_{LOGS,METRICS,TRACES}_*` variables win
over the general ones. The variables are read on each export. With no endpoint set, or a
protocol other than `grpc` or `http/protobuf` (logged once), exports succeed and the data is
dropped. A failed forward fails the pod's export, which the sender
retries. The scope also installs the `instrumentations.telemetry.googleapis.com` CRD. Setting
the scope to `NONE` removes the Service and keeps the CRD, the namespace and your objects
(FR-GKE-019).
With Managed Prometheus enabled (the default on Autopilot), a cluster has GMP's `PodMonitoring`
and `ClusterPodMonitoring` CRDs. With the same OTLP endpoint set, the Instance scrapes the pod
endpoints they select through the API server, at each endpoint's `interval` and `timeout`
(ADR 0038). It applies `metricRelabeling`, seeing a histogram or summary as one series under its
family's name, and exports metrics named as the OTel Collector's `prometheus` receiver names them
by default, with the attributes above, `service.name` (the PodMonitoring's or
ClusterPodMonitoring's name) and `service.instance.id` (`<pod>:<port>`) (FR-GKE-020). Endpoints'
`authorization`, `basicAuth`, `oauth2`, `tls` and `proxyUrl`, and `limits`, are not applied; the
object's `ConfigurationCreateSuccess` condition names any that are set. Disabling Managed
Prometheus stops the scraping and keeps the CRDs and your objects.
While the Managed OpenTelemetry scope is on, an `Instrumentation` object
(`telemetry.googleapis.com/v1alpha1`) with `autoInstrumentationConfig.configInjection.enabled:
true` sets GKE's OTel SDK variables in the containers and native sidecars of new pods its
`selector` picks in its namespace:
`OTEL_EXPORTER_OTLP_ENDPOINT` (the managed collector's port 4318), `OTEL_TRACES_SAMPLER` and
`_ARG`, `OTEL_METRIC_EXPORT_INTERVAL`, and `OTEL_{TRACES,METRICS,LOGS}_EXPORTER` (`none` for a
provider set to `null` in `otelSDKConfig`). It also sets the generative AI upload variables
when `promptsResponses.uploadBasePath` is set, and `k8s.pod.uid` for `hostNetwork` pods. When
several objects select a pod, the most recently updated one applies. GKE's values replace a
pod's own variables of the same name, except that a `hostNetwork` pod's own
`OTEL_RESOURCE_ATTRIBUTES` are kept after `k8s.pod.uid`. Existing pods are unchanged until they
are recreated (FR-GKE-021).
`LoadBalancer` Services are given node addresses on the cluster's VPC by k3s's built-in service
load balancer (servicelb), the emulator's in-cluster L4 allocator (FR-GKE-009). On a VM runtime,
or when the cluster's subnetwork is a Translated network, the host can't reach node addresses,
so the emulator serves them instead: on a loopback address, reported as the Service's ingress
and by `groundfog env` as `GROUNDFOG_GKE_<CLUSTER>_<NAMESPACE>_<SERVICE>_<PORT>`, and relayed to the
Service's node port. Only TCP ports are served. When the emulator itself runs in a container, see
"Container image".

Cloud Build knobs: `build.concurrency` in `groundfog.yaml` (`GROUNDFOG_BUILD_CONCURRENCY`,
`--build-concurrency`, default 4) caps how many Builds are `WORKING` at once; the rest wait
`QUEUED` until their `queueTtl` passes. A Reset cancels every Build and removes its containers
and volumes, and keeps the Build daemon's cache; a Build that was `QUEUED` or `WORKING` when a State snapshot was saved restores as
`INTERNAL_ERROR`.

Build steps get the environment of a GKE pod from the Build agent, one Sidecar agent per Instance
on the Build network: `gcloud` and client-library steps need no Endpoint override. The agent is
the steps' DNS server and answers `metadata.google.internal`, the Google front end's hostnames
and every `LOCATION-docker.pkg.dev` with its own address, where it relays `:443` to the front end,
serves the metadata server as the step's Build's service account on `:80` and proxies Artifact
Registry over plain HTTP on `:5000` with that account's token. Under `enforce` a step's call to a
Google API without credentials is refused, as from a GKE pod (see "Real hostnames: GKE pods and
host mode").

Every step gets `/var/run/docker.sock` of the Build daemon (ADR 0016), one privileged
Docker-in-Docker container per Instance (`docker:29.10.1-dind`) started with the first Build, so
`gcr.io/cloud-builders/docker` and `docker` steps build, run and push images unmodified, and
`docker run --network=cloudbuild` reaches containers started earlier by name. Unlike on GCP, the
steps themselves are not on `cloudbuild`, so a step reaches such a container only from another
container on it, not by name from the step. The host runtime
only ever runs the daemon and the step containers. Its image cache is a volume that survives
Builds, Reset and restarts of a Persistent Instance, and is removed with the Instance's data;
unlike on GCP, Builds share it. `GET /_emu/v1/build/daemon` reports its size, and
`POST /_emu/v1/build/daemon/prune` empties it. The containers steps start in the daemon are
removed once no Build runs. The daemon reaches every `LOCATION-docker.pkg.dev` through the
Build agent's registry proxy, with the credentials the docker CLI sends it: every Build's
`/builder/home/.docker/config.json` holds its service account's for every Artifact Registry
location, as on Cloud Build. Once the steps succeed, `images` (and `artifacts.images`) are pushed
and listed with their digests in `results.images`, and the files `artifacts.objects.paths` match
in `/workspace` are uploaded under `artifacts.objects.location`, with the manifest
`artifacts-BUILD_ID.json`, `results.artifactManifest` and `results.numArtifacts`; Maven, Python,
npm and Go artifacts answer `UNIMPLEMENTED`. A runtime that refuses privileged containers, such
as Docker with userns-remap, fails every Build saying so, and `groundfog doctor` flags it. Every step gets the Instance CA
bundle at `/etc/groundfog/certs/ca-certificates.crt` and over `/etc/ssl/certs/ca-certificates.crt`,
`SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE` and `NODE_EXTRA_CA_CERTS` set to it, and `GCE_METADATA_HOST`
and `GCE_METADATA_IP` set to the agent's address; unlike on GCP, the metadata server is not at
169.254.169.254, which steps cannot route to. The legacy `PROJECT_NUMBER@cloudbuild.gserviceaccount.com`
exists in every Project with Cloud Build Service Account (`roles/cloudbuild.builds.builder`) on it.

A Build's source is a `storageSource` tarball (gzipped, plain or zip), extracted into `/workspace`
at the `generation` given (a generation that is gone fails the Build `FETCH_SOURCE_FAILED`), or a
`gitSource` cloned at its `revision` (branch, tag or commit) with the `alpine/git` image. Other
sources answer `UNIMPLEMENTED`. Every step's output goes to `log-BUILD_ID.txt` in the Build's
`logsBucket` while it runs, under its path prefix if it has one; without one the Build gets
`gs://PROJECT_NUMBER.cloudbuild-logs.googleusercontent.com`, which the emulator creates.
`options.logging` is recorded, and the log always goes to Cloud Storage. `logUrl` opens the Build in
the Web console.

Substitutions expand when the Build is created, in each step's `name`, `args`, `env`, `dir` and
`entrypoint`, in `images`, `tags`, `logsBucket`, `artifacts` and each `availableSecrets` `versionName`,
and the Build shows the expanded values. The built-ins are `$PROJECT_ID`, `$PROJECT_NUMBER`, `$BUILD_ID`,
`$LOCATION`, `$SERVICE_ACCOUNT` and `$SERVICE_ACCOUNT_EMAIL`. The source and Build trigger ones, such as
`$COMMIT_SHA` and `$BRANCH_NAME`, are empty unless something sets them. User `$_KEY` and `${_KEY}`
substitutions expand too, and `$$` is a literal `$`. As on GCP, a `script` isn't substituted. Under
`options.substitutionOption: MUST_MATCH` (the default), an unused user substitution or a `$_KEY`
with no value fails `builds.create` with `INVALID_ARGUMENT`. `ALLOW_LOOSE` allows both. A `$KEY` that
isn't a built-in always fails. `options.dynamicSubstitutions` enables bash parameter expansion
(`${_SHA:0:7}`, `${_REF##*/}`, `${_X/a/b}`, `${_X,,}`, ...) and lets user values refer to other
substitutions. `availableSecrets.secretManager` versions are read as the Build's service account
when it starts, so under `enforce` the account needs `secretmanager.versions.access`. A version
that can't be read fails the Build. Each payload is set as its `env` in the steps that list it in
`secretEnv` (or in `options.secretEnv`), and shows as `[REDACTED]` in the log, along with each line of
a multi-line payload that is 8 characters or longer. Unlike on GCP as far as is known, this masking
is deliberate emulator behaviour. Cloud KMS `secrets` and `availableSecrets.inline` answer
`UNIMPLEMENTED`.

Build triggers are created, read (by ID or name), listed, patched and deleted at
`projects/*/triggers` and `projects/*/locations/*/triggers`. A Build trigger's Build is its inline
`build`, or the Build config file its `filename` (with `sourceToBuild`) or `gitFileSource` names,
read from the public Git repository with the `alpine/git` image. Its source is `sourceToBuild`, or
else the `build`'s own `gitSource` or `storageSource`; `triggers.run` builds at the branch, tag or
commit its source names, and adds that source's `substitutions`. A `pubsubConfig` Build trigger makes
the push subscription `gcb-TRIGGER` (`gcb-LOCATION-TRIGGER` for a regional one) to its topic,
reported in `pubsubConfig.subscription` and deleted with the Build trigger, and starts one Build per
message, a Cloud Storage notification to the topic included. `triggers.webhook` starts a Build of a
`webhookConfig` Build trigger when its `secret` query parameter is the payload of the Build trigger's
Secret Manager secret version, read as `service-PROJECT_NUMBER@gcp-sa-cloudbuild.iam.gserviceaccount.com`;
a wrong or missing secret is refused with `PERMISSION_DENIED`. The Build trigger's `substitutions` bind
to the push or webhook body, as on GCP: `$(body.message.data)` (the decoded data as sent, with JSON
data walked further, as in `$(body.message.data.tag)`), `$(body.message.attributes.KEY)`, `$(body.ref)`. Its
Builds get `$TRIGGER_NAME`, `$TRIGGER_BUILD_CONFIG_PATH` and, from the Git revision they build,
`$BRANCH_NAME`, `$TAG_NAME`, `$REF_NAME`, `$COMMIT_SHA`, `$REVISION_ID`, `$REPO_NAME` and
`$REPO_FULL_NAME`, `buildTriggerId` and the tag `trigger-ID`. `github`, `triggerTemplate` and
`repositoryEventConfig` are Recorded: no SCM event fires them, and running one without
`sourceToBuild` answers `UNIMPLEMENTED`, as do `autodetect` and Cloud Source Repositories. `filter`,
`includedFiles` and `ignoredFiles` are Recorded. Worker pools are Recorded: they are created,
patched and deleted through Operations, and a Build naming one in `options.pool.name` runs on the
Build daemon like any other. A Seed file's `build` section declares Build triggers and worker pools,
which `groundfog export` writes back.

gcloud can't stream the log outside Host mode (SRS 11.3): it reads it from
`storage.UNIVERSE_DOMAIN`, ignoring endpoint overrides, so `gcloud builds submit` fails even when
the Build succeeds, and `--suppress-logs` doesn't help, since gcloud still reads the log. Pass
`--async`, or set `options.logging: NONE` in the build config, which makes gcloud wait without
reading the log and exit non-zero for a failed Build. Then read the log with
`gcloud storage cat gs://BUCKET/log-BUILD_ID.txt`, in the Web console or at `logUrl`. In Host mode,
`eval "$(groundfog env --no-universe)"` points gcloud at `storage.googleapis.com`, and the log streams.

Pods reach an external load balancer by its public address, as on GCP: the emulated DNS answers
them with the forwarding rule's own IP (host clients still get the local listener), and the
`lb-edge` container serves those IPs on the external network. Nodes with external IPs route
them to it directly, and the backend sees the node's address; private nodes go through Cloud
NAT, so they need one, and the backend sees the NAT's address (ADR 0007).

### GKE sizing

Each GKE cluster runs a Cluster server (a k3s server container), and each node is a privileged
k3s agent container with its own containerd and image store. Neither has a memory or CPU limit.
A node's machine shape (`e2-medium`, `ek-standard-8`, ...) is only what it advertises to the
scheduler: it reserves no memory on the Runtime machine (the host, or the VM of Docker Desktop,
Colima or Podman machine), so a cluster that is half empty by GKE's measure can still exhaust it
(ADR 0031). Size the Runtime machine by what the containers use instead:

| Container | Idle memory (mean / peak) | Idle CPU (mean) | Load memory (mean / peak) | Load CPU (mean / peak) |
|---|---|---|---|---|
| Cluster server, 1 node | 345 / 357 MiB | 37m | 423 / 430 MiB | 151m / 271m |
| Cluster server, 5 nodes | 427 / 444 MiB | 33m | 495 / 507 MiB | 304m / 735m |
| First node | 289 / 295 MiB | 51m | 252 / 261 MiB | 179m / 671m |
| Each further node | 127 / 139 MiB | 21m | 158 / 161 MiB | 114m / 467m |

The figures **exclude your pods**: the nodes ran only pause containers, so a node's figure is the
k3s agent, containerd and the system pods it runs (the first node runs CoreDNS, metrics-server
and the local-path provisioner, hence its larger figure). Add what your pods use. "Each further
node" is the 5-node figure minus the 1-node figure, divided by 4. Memory is what `docker stats`
reports: the container's cgroup memory less inactive page cache, which is why a node can read
lower under load than idle.

For a Runtime machine running C clusters with N nodes in all (every node, each cluster's first
included):

- **Memory:** `C × 768 MiB + N × 256 MiB + 2 GiB`, plus your pods. The per-node term covers a
  node and what it adds to its Cluster server: about 180 MiB measured (161 MiB, plus 19 MiB on
  the Cluster server). The per-cluster term covers the Cluster server and the system pods only its
  first node runs: about 565 MiB measured (430 MiB, plus the first node's 295 MiB less a further
  node's 161 MiB). Each is rounded up by 35 to 45%. The 2 GiB headroom is for the Runtime
  machine's own system, the runtime and the Instance's other Managed containers (`lb-edge`,
  Cloud NAT, Cloud SQL, Build).
- **CPU:** `C × 1 + N × 0.5` vCPUs, rounded up, at least 2. Too few CPUs slows pod starts and the
  Kubernetes API down; too little memory gets containers OOM-killed, the Cluster server among
  them.

| Clusters, nodes | Memory before your pods | CPUs |
|---|---|---|
| 1 cluster, 5 nodes (the default Node limit) | 768 MiB + 1280 MiB + 2 GiB = **4 GiB** | 4 |
| 1 cluster, 8 nodes (`--gke-max-nodes 8`) | 768 MiB + 2048 MiB + 2 GiB = **4.75 GiB** | 5 |

So a 16 GiB Runtime machine (Docker Desktop's VM, say) running 8 nodes leaves about 11 GiB for pods, however much
memory the nodes' machine shapes advertise (8 `ek-standard-2` nodes advertise 64 GB).

**The Instance warns, and never refuses.** Each time its GKE node count changes (a cluster
created or deleted, a node pool resized, an Autopilot scale-up or scale-down) and when it starts
with nodes already there, the Instance works out this formula's memory, before your pods, for
all its clusters together, and compares it with the memory the runtime reports for the Runtime
machine. When the formula first needs more, it logs one warning, and logs again only after
dropping back within it. `groundfog status` shows a `gke      overcommitted: ...` line while it does, and
`groundfog status --json` carries the figures as `info.gke.overcommit` (`estimateBytes`,
`machineBytes`, `nodes`, `overcommitted`; absent if the runtime reports no memory). Nodes start
exactly as they would without it: only the Node limit refuses nodes (ADR 0031).

**How it was measured:** `just gke-sizing` (the `TestGKESizing` test in `e2e/`) on groundfog
v0.14.0-70-g18a7efe, GKE `1.36.5-gke.100` (`rancher/k3s:v1.36.5-k3s1`), Docker 29.9.3 on Ubuntu
26.04.1 (Linux 7.0, cgroup v2, 8 CPUs, 60.5 GiB); the test logs each of these. It creates an Autopilot cluster and samples the
Cluster server and node containers with `docker stats` every 10 s for 3 min, after 3 min to
settle, in four phases: 1 node idle, 1 node under load, 5 nodes idle and 5 nodes under load. The
cluster scales to 5 nodes for a Deployment of 5 pause pods that each request 1 vCPU, so no two
fit on a node. **Load** is a client listing every pod, node and event in the cluster in turn every
100 ms, while a Deployment of 2 pause pods per node (50m, 52Mi each) has every pod replaced every
20 s. Rerun it when the k3s image changes; `just gke-sizing 8` measures at 8 nodes instead of 5,
and `GROUNDFOG_GKE_SIZING_CLI=podman` samples with `podman stats`.

### Kubernetes Services from the host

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

Aliases come from the `127.0.0.2`–`127.0.0.254` pool that Cloud SQL instances and forwarding rules
also use. On macOS run `sudo groundfog loopback install` first; Linux and Windows route all of
`127.0.0.0/8` already and need no install. When no alias is free, or on a Mac without them, the DNS
answers SERVFAIL and the emulator logs why; `groundfog doctor` flags both. `groundfog status` lists the
Services that hold aliases. The host must allow binding a Service's port: Linux refuses ports below
1024 to non-root users unless `net.ipv4.ip_unprivileged_port_start` allows them, and those ports
aren't served. Windows has no privileged ports, but a Service port in one of Windows' excluded port
ranges isn't served on its alias (`netsh int ipv4 show excludedportrange protocol=tcp` lists them).
A Containerized Instance has no host loopback, so it doesn't answer these names.

### A cluster's DNS endpoint

A cluster's control plane endpoints are reported as set and can be changed in place, as on GKE:
`controlPlaneEndpointsConfig.ipEndpointsConfig` (`enabled`, `enablePublicEndpoint`, authorized
networks) and `dnsEndpointConfig`, or `privateClusterConfig.enablePrivateEndpoint`. Turning IP
endpoints off changes only what the cluster reports: the emulator still serves the Kubernetes API
on its IP and `--gke-bind` addresses, which its own kubeconfig uses. The one change refused is a
public endpoint for a cluster created without one, which needs the cluster recreated.

With `dnsEndpointConfig` set, the cluster reports a DNS endpoint in GKE's form,
`gke-<hash>-<project number>.<location>.gke.goog`, which never moves (ADR 0091). For
`gcloud container clusters get-credentials --dns-endpoint` (which gcloud also picks when IP
endpoints are off) to work from the host:

- Send `gke.goog` to the emulator's DNS: `groundfog dns install --suffix gke.goog`. It isn't routed
  by default, since every `*.gke.goog` name then resolves only for the emulator's clusters.
- Trust the Instance CA with `groundfog ca install`: gcloud's kubeconfig for a DNS endpoint carries
  no CA.
- Let the emulator listen on port 443. The name resolves to a Loopback alias shared by every
  cluster; on Linux an unprivileged process needs
  `sudo sysctl net.ipv4.ip_unprivileged_port_start=443`, and on macOS the emulator listens on the
  wildcard address, serving loopback connections only. `groundfog status` shows where it serves, and
  `groundfog doctor` says why when it can't.

A request needs `container.clusters.connect` on the cluster (in `roles/container.clusterViewer`,
`roles/container.viewer`, `roles/container.developer` and the basic roles) and a DNS endpoint with
`allowExternalTraffic`, since the host is outside Google Cloud. It then runs on the API server as
the caller, as through the Connect gateway.

### VPC workloads reaching the host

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

### Real hostnames: GKE pods and host mode

The emulator includes a Google front end (Service endpoint `frontend`, a dynamic port unless you
pass `--port frontend=N`). It terminates TLS for the real hostnames the API gateway serves
(`storage.googleapis.com`, `pubsub.googleapis.com`, `sqladmin.googleapis.com`,
`iamcredentials.googleapis.com`, `oauth2.googleapis.com`, …) and for every
`LOCATION-docker.pkg.dev`. Certificates come from the instance CA (`<data-dir>/ca.pem`). It then
passes HTTP/1.1, HTTP/2 and gRPC through to the emulator unchanged. APIs the emulator doesn't
serve (`logging.googleapis.com`, …) are never redirected.

**GKE pods** use real hostnames automatically. Each node answers DNS for the served names with
169.254.169.254 and relays port 443 there to the Google front end. A mutating admission webhook mounts a
bundle of the host's Public roots plus the Instance CA at `/etc/ssl/certs/ca-certificates.crt`
and `/etc/groundfog/certs/`. It also sets `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`,
`NODE_EXTRA_CA_CERTS` and `GCE_METADATA_HOST`. Unmodified Go, Python, Java and Node clients get
Workload Identity tokens from the metadata server and reach the emulated Services without any
Endpoint override. To opt a namespace or a pod out, label it `groundfog.dev/inject=disabled`;
`kube-system` is always skipped. Nodes also trust the CA in their own system store.

Under `--iam-mode enforce`, pods and Build steps must sign in, as on GCP: with Workload
Identity, with a node or Build service account through the metadata server, or with a key. A
pod's request without credentials, or with the `owner` token, is refused with 401
`CREDENTIALS_MISSING` on the API gateway and a Bearer challenge on the registry. A Cloud Storage
V4 signed URL is credentials: the signature alone decides, by the signer's permissions, and the
Request log names the signer. Under `audit`
it is still the Default principal, and the Instance logs that `enforce` would refuse it. The
Workload front-end relays and registry proxies of GKE nodes and the Build agent reach Service
endpoints of their own, `frontend-workload` and `ar-workload`, which mark their requests as a
Workload caller's. Host
clients, Host mode and the Registry relay keep the Default principal (ADR 0092).

GKE nodes pull every image through the emulator's registry, as their node pool's service account,
and never fall back to the image's own registry (ADR 0095). Public images on other registries come
through Artifact Registry's anonymous pull-through cache. A private image on another registry, such
as `ghcr.io` with an `imagePullSecret`, can't be pulled: push it to an emulated Artifact Registry
repository instead. A Docker Hub rate limit on the cache fails the pull until it lifts. Only the
node's own pulls use the node service account: a pod's own requests to the node's registry proxy
on port 5000 carry the pod's credentials, if any.

Containers that a pod starts itself, such as the ones BuildKit runs for a Dockerfile's `RUN`
lines, get the cluster's DNS but not the CA, so `storage.googleapis.com` fails TLS in them.
`go mod download` fails this way, because proxy.golang.org redirects every download to a bucket
there. Label the pod that starts them `groundfog.dev/googleapis=real`. The webhook then points the
pod's DNS, which its containers inherit, at a resolver on the node that resolves
`*.googleapis.com` through Cloud DNS to real Google, as on GCP. Every other name, including
`LOCATION-docker.pkg.dev`, still resolves through the cluster. The pod's calls to every
`googleapis.com` API are then deliberately Escaped requests, so the label suits public data and
anonymous calls only; on private nodes they need Cloud NAT. A pod that sets `dnsPolicy: None`
keeps its own DNS, and a `dnsConfig` of its own is merged in. The label does nothing in
`kube-system` or with `groundfog.dev/inject=disabled` (ADR 0019).

The pod's own containers do trust the CA, so one that reads a bucket the Instance doesn't have,
such as a public one on real Cloud Storage, gets 404 `NoSuchBucket` from the Google front end
instead. Playwright's browser download fails this way, since `cdn.playwright.dev` redirects to the
`chrome-for-testing-public` bucket, and so does the Go module proxy, which redirects to
`proxy-golang-org-prod`. The fix is the same `groundfog.dev/googleapis=real` label on that pod. Its
`googleapis.com` calls are then Escaped requests, as above, so it loses the emulated
`googleapis.com` Services and the Instance's Workload Identity tokens. A workload that needs both
public buckets and the emulated Services should download in a separate labelled pod, or at image
build time. A pod doesn't get a Read-through: that applies only to clients of `--gfe-bind`
(ADR 0019, ADR 0021).

```yaml
metadata:
  labels:
    groundfog.dev/googleapis: real   # e.g. on the BuildKit pod or a Playwright download pod
```

**Host mode** (`groundfog start --host-mode`, Linux hosts only: `start` refuses it on macOS and Windows,
in a Containerized Instance on a VM runtime, and on a Linux host whose runtime is a VM runtime, such as Docker Desktop,
where the VM relay is on) does the
same for host processes without root. It starts a labelled container (`groundfog-<id>-hostmode`) that the host reaches at its
container IP. The container serves HTTPS on :443, plain HTTP on :80 and DNS on :53, answering the
served names with its own IP. It forwards other `googleapis.com`/`pkg.dev` names to your real
upstream resolvers and everything else to the emulated Cloud DNS. `groundfog env` prints the IP as
`GROUNDFOG_HOST_MODE_IP` and writes setup steps to stderr. There are two ways to send the names
there:

```sh
# per-domain DNS routing with systemd-resolved (lasts until the bridge restarts)
sudo resolvectl dns <bridge-if> <ip> && sudo resolvectl domain <bridge-if> ~googleapis.com ~pkg.dev
# or a static /etc/hosts block (remove it when done)
groundfog hosts | sudo tee -a /etc/hosts
```

Then trust the CA with `groundfog ca install`. On Linux and macOS it goes in the system trust store;
on Linux it also goes in Docker's and containerd's per-registry trust for every
`LOCATION-docker.pkg.dev`, and, with `certutil` (`libnss3-tools`), in the browser NSS databases:
Chrome's `~/.pki/nssdb`, the Chromium snap's and the flatpak Chromium's and Chrome's own databases
(each only once the browser has run), and every native, snap and flatpak Firefox profile.
containerd's trust is a `/etc/containerd/certs.d/HOST/hosts.toml` file. A kubelet on the host pulls through containerd's
CRI, which reads it only when CRI's `config_path` includes that folder, which by default is so only
from containerd 2.2. Otherwise `ca install` and `groundfog doctor` print the `config.toml` change to
make, followed by `sudo systemctl restart containerd`. Emulated GKE clusters are not affected:
their nodes pull with their own registry settings. Colima and Podman
machine keep their own registry trust inside their VM, so for them `ca install` prints the
command to run there; Docker Desktop and OrbStack use the macOS keychain. Docker Desktop reads
it only when it starts, so `ca install` and `ca uninstall` tell you to restart it. On Windows it
adds the CA to the current user's ROOT certificate store with `certutil -user -addstore Root`,
which needs no administrator rights. Windows shows a security dialog to confirm the change, and
another for `groundfog ca uninstall`; choose Yes. The macOS System keychain and the Windows Root store
keep every CA added to them, so `ca install` first removes the Instance's earlier CAs there (those
named `groundfog local CA (<instance>)` left by a wiped data directory or a rotation), each with its
own Windows dialog, and `ca uninstall` removes them all; another Instance's CA is never touched.
Windows' `curl.exe` (Schannel) also checks revocation: every certificate the Instance CA issues names an empty CRL that the API gateway
serves at `http://<--bind address, or 127.0.0.1>:<gateway port>/ca.crl` (ADR 0046). The CRL is
served only on the Instance's own host, so curl on another Windows machine reaching the Instance
through `--gfe-bind` still needs `--ssl-revoke-best-effort`. The URL names the port the gateway
listens on, so on a Windows host publish a Containerized Instance's gateway on the same port
(`-p 4443:4443`). `groundfog ca rotate` replaces the CA in the browser NSS
databases, and `groundfog doctor` reports where it is trusted: the OS store, the browser NSS databases,
and Docker's and containerd's registry trust; for a VM runtime it notes that it cannot check and
repeats `ca install`'s advice. `ca install --cert FILE` and
`ca uninstall --cert FILE` (`-` for stdin) do the same for another CA certificate, such as a
Containerized Instance's (see "Trusting the CA on the host"). The Web console's Certificate Manager
view rotates a running Instance's CA too (Rotate CA), but changes no Host trust: run `groundfog ca install`
afterwards. Or trust it per shell with
`eval "$(groundfog env --trust)"`. That sets `SSL_CERT_FILE` to `<data-dir>/ca-bundle.pem`, which
holds the host's Public roots plus the Instance CA. The Public roots are the root CAs the host
trusts for public sites: its system bundle file on Linux, the roots the keychain trusts on macOS
(system roots, plus those an admin or user trusted, minus those they denied), and the ROOT
certificate store on Windows. They never include another Instance's CA, even one `ca install` put
in the host's trust store. On macOS, Apple's date-limited distrusts (such as Entrust's) don't carry
over to the bundle; if the keychain can't be read, `/etc/ssl/cert.pem` is used and `groundfog doctor`
warns. An Instance reads them when it starts. `groundfog env` always exports `GROUNDFOG_CA_FILE`. To test without changing the host, use `curl
--resolve storage.googleapis.com:443:<ip> --cacert "$GROUNDFOG_CA_FILE" …`, or give Go clients a
`net.Resolver` that dials `<ip>:53`.

### Configuration

Flags > `GROUNDFOG_*` env vars > `groundfog.yaml` > defaults. Under `CI=true`, `groundfog` commands default to
`--ephemeral`, JSON logs and no Web console; an explicit flag, env var or config file setting wins.
An `emutest` Instance does not take these defaults: it logs text and serves the Web console in CI too. The IAM enforcement level is `audit` by default (`--iam-mode off|audit|enforce`);
`PUT /_emu/v1/iam/enforcement` with `{"level":"enforce"}` switches it while the Instance runs.
Under `enforce` the API gateway refuses failed credentials with 401 `ACCESS_TOKEN_TYPE_UNSUPPORTED`:
an unknown Bearer token (the scheme in any case), a bare `Bearer`, or an Authorization header in
any other scheme, unless the Service it reaches verifies that scheme itself, as Cloud Storage does
V4 signatures on its XML API (ADR 0093). Under `audit` and `off` they are the Default principal's.
IAM v2 deny policies (`google_iam_deny_policy`, `/iam/v2/policies/…/denypolicies`) are checked
before any allow policy and bind every Principal they name, the Default principal included;
internal calls with no Principal are exempt. Under `audit` a denied call is logged and allowed.
Denial conditions on `request.time` and `resource.*` are evaluated; conditions on resource tags
are refused, since the emulator has no tags.

### Deterministic Instances

`--deterministic` (`emutest.WithDeterministic()`) makes generated IDs and timestamps the same run
to run, for golden-file tests. The clock starts at 2026-01-01T00:00:00Z and moves 1 ms each time
an API request arrives; every timestamp within one request is the same, and real time passing
never moves it. `groundfog time advance` still moves it on purpose, and `groundfog time reset` takes that
back off. The guarantee holds for a client
that sends one API request at a time. Console and admin API traffic (`/_emu/`) does not move the
clock, so it does not affect the output. Operations with no `--lro-latency` come back `DONE` from
the call that started them. Operations backed by runtime containers (GKE clusters, Cloud SQL
instances, backups, imports and exports) and any operation once latency is configured are outside
the guarantee, and so are Delegated Projects: the guarantee covers local Projects only. It also
covers only runs that start empty. A restart on a `--data-dir` that holds state starts the clock and
the ID counter again, so new timestamps can be older than stored ones and new IDs can repeat them.

### Seed files

Top-level keys are `projects`, `faults` and Service IDs (`iam`, `compute`, `gcs`, `pubsub`,
`dns`, `ar`, `sql`, `gke`). Each Service documents its section in its `seed.go`.

A seed file is treated as untrusted, since it may come from a repository someone else wrote. Every
file it names (GCS `path`, `*File`, `dataFile`, `definitionFile`, `initSQL.file`, `keyFile`) must lie
inside the seed file's own directory: absolute paths, `..` that leaves it and symlinks that lead out
are refused (ADR 0102). A seed uploaded as a body (`POST /_emu/v1/seed`, the Web console) has no
directory, so it may name no files; start with `--seed FILE` or `POST /_emu/v1/seed?path=FILE`
instead.

### Go tests

`groundfog.dev/emutest` runs an in-process Instance with the Services you name
(plus their dependencies), on dynamic ports, Ephemeral by default. `emutest.Start(t, …)` runs one
for a test and stops it at the test's cleanup:

```go
inst := emutest.Start(t, []string{"gcs", "pubsub", "secrets", "dns"})

sc := inst.Storage(t)              // *storage.Client, closed at cleanup
ps := inst.PubSub(t, "my-project") // *pubsub.Client (cloud.google.com/go/pubsub/v2)

// Endpoint overrides for any gRPC client library: the API gateway, no authentication, insecure transport.
sm, err := secretmanager.NewClient(ctx, inst.GRPCOptions()...)

// Endpoint overrides for any REST client library, by API name: "storage", "compute", "dns", "sqladmin", …
opts, err := inst.HTTPOptions("dns") // fails for an API the Instance doesn't serve
svc, err := dns.NewService(ctx, opts...)

inst.Setenv(t) // or the client env vars (STORAGE_EMULATOR_HOST, …) for this test
```

To share one Instance across a package's tests, start it in `TestMain` with `emutest.New` and
stop it with `Close`, which also removes its temporary data dir (unless its containers could not be
removed; the next test process reclaims them then):

```go
var inst *emutest.Instance

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	if inst, err = emutest.New(ctx, []string{"gcs"}); err != nil {
		log.Fatal(err)
	}
	code := m.Run()
	_ = inst.Close(ctx)
	os.Exit(code)
}
```

Options, for `Start` and `New`:

| Option | Effect |
| --- | --- |
| `WithSeed(path)` | Applies a Seed file before the Instance is ready |
| `WithDataDir(dir)` | A Persistent Instance in `dir` instead of an Ephemeral one. Its networks and volumes outlive the test until `groundfog prune` |
| `WithTestDataDir(t, dir)` | A Persistent Instance in a Test data dir, such as `t.TempDir()`. Restarts within the test keep its state, and its containers, networks and volumes are removed when the test ends |
| `WithOperationLatency(serviceID, d)` | The Service's Operations complete after `d` (`--lro-latency`) |
| `WithStrictProjects()` | Refuses undeclared projects (`--strict-projects`) |
| `WithOffline()` | Never reaches the internet (`--offline`) |
| `WithIAMMode(mode)` | `off`, `audit` or `enforce` |
| `WithDeterministic()` | A Deterministic Instance (see above) |
| `WithConsole()` | Serves the Web console |
| `WithSQLHostClients()` | Cloud SQL host clients on loopback (below) |

A test run that is interrupted (`^C`, `go test -timeout`, a killed CI job) runs no cleanups, so its
Instances' containers, networks and volumes stay behind. The first Instance of the next test
process that starts one reclaims them, along with the Ephemeral and `WithTestDataDir` dirs that
held them. A test holds a lock on a file in its dir until its Instance's resources are removed, so
only the dirs of tests that have ended are reclaimed. `WithDataDir` dirs never are; `groundfog prune`
removes what their Instances leave. A failed reclaim is logged and never fails the test.

Set `GROUNDFOG_TEST_LOG=1` to see the emulator's logs, or `GROUNDFOG_TEST_LOG_DIR` to keep each Instance's
debug log in a file there named after its test. `RequireRuntime(t)` skips a test without a
container runtime; GKE tests call `HoldClusterSlot(t)` to limit how many clusters run at once
(`GROUNDFOG_TEST_CLUSTERS`, default 2).

On a VM runtime, Cloud SQL instances started by `emutest` serve no host clients on a loopback
address, so a test reaches each one on its published port (`GROUNDFOG_SQL_<INSTANCE>`).
`emutest.WithSQLHostClients()` serves them as `groundfog` does, for tests that dial the address an
instance reports. On a host without loopback aliases, such a test waits until no other `emutest`
test of the same user is serving on `127.0.0.1`.

### GitHub Actions

```yaml
- uses: groundfog-dev/setup-groundfog@v0
  with:
    services: gcs,pubsub,sql
    seed: test/emu-seed.yaml
```

This installs the release binary after checking it against `SHA256SUMS`, and starts the
instance once the seed has been applied. It exports `groundfog env` to later steps. When the job
fails, it uploads the logs, request log, resource dump and kubeconfig as an artifact. The action
lives in [groundfog-dev/setup-groundfog](https://github.com/groundfog-dev/setup-groundfog),
with its own releases: `@v0` follows its latest 0.x release, and `@v0.1.0` pins one. Its
`version` input picks the groundfog release to install (default `latest`).

### Container image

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
and the Web console need the admin token (see "Binding beyond loopback"): `docker logs groundfog`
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
(`docs/adr/0011-lan-binding-requires-credentials.md`).

#### Trusting the CA on the host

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

A load balancer forwarding rule listens on a loopback address inside the container, which `-p`
never forwards to, so each rule is also served on a port the container publishes (ADR 0012), and
`groundfog env` prints the host side of that port as the rule's `GROUNDFOG_LB_*` variables (see "Service
endpoints"). Without the Docker socket,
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
see the Podman step under "Container runtime".

A container on the host's network (`--network host`) isn't a Containerized Instance, and runs as
on the host. When the runtime can't tell (no Docker socket, or it can't find the emulator's
container), set `--containerized=false` to say so (see below).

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

As a GitHub Actions service container (the job waits for the health check):

```yaml
services:
  groundfog:
    image: groundfog/groundfog:0
    ports: ["4562:4562", "4443:4443", "8085:8085"]
env:
  STORAGE_EMULATOR_HOST: http://localhost:4443
  PUBSUB_EMULATOR_HOST: localhost:8085
```

### Verifying a release

Each release is a signed release: its release workflow signs it with keyless cosign. `SHA256SUMS.sigstore.json`
signs `SHA256SUMS`, which covers every binary. Each binary also has an SPDX SBOM
(`groundfog-<os>-<arch>.spdx.json`) and SLSA provenance, recorded as GitHub attestations. With
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/) and the
[GitHub CLI](https://cli.github.com/), in the directory you downloaded `SHA256SUMS`,
`SHA256SUMS.sigstore.json` and the binary to:

```sh
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify groundfog-linux-amd64 --repo groundfog-dev/groundfog
```

Each release also carries its provenance as `groundfog.intoto.jsonl`, which verifies without
looking the attestation up:

```sh
gh attestation verify groundfog-linux-amd64 --bundle groundfog.intoto.jsonl --repo groundfog-dev/groundfog
```

The project was called gcpemu, at `linuxuser586/gcpemu`, up to v0.19.2 (ADR 0104). Those releases
keep their original names and signer: the binaries are `gcpemu-<os>-<arch>`, the provenance asset
is `gcpemu.intoto.jsonl`, and the certificate identity above accepts both repositories. Their
attestations stay stored under the old owner, so look them up with `--owner linuxuser586`, or
verify the bundle with `--repo linuxuser586/gcpemu`:

```sh
gh attestation verify gcpemu-linux-amd64 --owner linuxuser586
gh attestation verify gcpemu-linux-amd64 --bundle gcpemu.intoto.jsonl --repo linuxuser586/gcpemu
```

Releases before v0.10.0-rc.2 have only `SHA256SUMS`: no signature, SBOM, provenance or
attestations.

The image is signed by digest in both registries (replace `X.Y.Z` with the version):

```sh
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com docker.io/groundfog/groundfog:X.Y.Z
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com ghcr.io/groundfog-dev/groundfog:X.Y.Z
```

The images of releases up to v0.19.2 are `docker.io/linuxuser586/gcpemu` and
`ghcr.io/linuxuser586/gcpemu`, and verify with the same identity.

A release whose signing fails is never published. If signing the image fails, its tags are
already pushed but unsigned, and `cosign verify` fails for them until the maintainer re-runs the
image job. See "Signing" in [docs/release.md](docs/release.md).

### Reference stack (SRS 11.2)

`e2e/` holds the Reference stack, the final acceptance test of the whole emulator: one OpenTofu root module
(`e2e/stack/`), a Go API (`e2e/app/`) and `TestReferenceStack`, which drives them against an
in-process emulator at IAM enforcement level `enforce`:

1. `tofu apply` creates a VPC and subnet (pod/service ranges), Cloud Router + NAT, a private
   GKE cluster with Workload Identity and a node pool, an Artifact Registry repo, buckets
   (static assets, uploads with a Pub/Sub notification), a topic with an OIDC push
   subscription, Cloud SQL Postgres 16 on a private IP with an IAM service account user,
   the `example.test.` zone and a global external ALB with Cloud CDN (backend bucket, NEG
   backend service with backend mTLS, managed certificate, HTTP→HTTPS redirect); a plan
   right after must be empty;
2. the app is built for amd64 and arm64 FROM scratch and pushed to AR, Istio is installed from
   its Helm charts (its ingress gateway requires the LB's client certificate), the app is deployed
   and a second apply (`api_neg_name`) adds the ingress gateway's GKE NEG to the load balancer;
3. `https://app.example.test/` (emulated DNS, emulator CA; Go client and curl) serves the
   bucket's page and the second request reports `X-Cache-Status: hit`;
4. `/api/health` goes LB → Istio → app; a client without the LB certificate is refused;
5. `/api/work` writes to GCS, inserts into Cloud SQL (Go connector, IAM auth) and publishes,
   using Workload Identity and no Endpoint override;
6. the bucket notification and the message arrive by push with a verified OIDC token; the
   pod then calls `https://app.example.test/api/health` itself, through Cloud NAT;
7. the pod reaches the internet through Cloud NAT, and neither the internet nor the load
   balancer after `nat_enabled=false`;
8. `app_storage_access=false` makes step 5 fail with `PERMISSION_DENIED`;
9. `urlMaps.invalidateCache` on `/*` makes the next request a `miss`;
10. `tofu destroy` leaves no containers (`groundfog status` lists the instance's containers).

```sh
just e2e                          # = GROUNDFOG_NET_TESTS=1 go test -tags e2e ./e2e -timeout 30m -v
GROUNDFOG_NET_TESTS=0 just e2e       # offline-ish: steps 1, 3, 9 and 10 only
```

`just e2e` runs the whole `e2e` package: the Reference stack and the Containerized Instance tests,
which build the OCI image and drive a Containerized Instance from the host. Those need Docker and
`GROUNDFOG_NET_TESTS=1`, and skip themselves otherwise. The 10-minute budget is the Reference stack's alone.

It needs a container runtime and `tofu` on `PATH`; `tofu init` downloads the `google` and `tls`
providers. Steps 2 and 4–8 download Helm and the Istio release for its charts (both pinned and
checksum-verified) and the Istio images and reach `https://example.com/`, so they only run with `GROUNDFOG_NET_TESTS=1`.
Downloads are cached in `$GROUNDFOG_E2E_CACHE` (default `<user cache dir>/groundfog-e2e`). The run
must finish within 10 minutes (`GROUNDFOG_E2E_BUDGET` overrides); it prints per-step timings.
With `emulator_gateway` empty the module targets real GCP (set `project` and `domain`).

### Autopilot acceptance (SRS 11.4)

The Reference stack stays on a Standard cluster; `TestAutopilot` accepts Autopilot on its own.
For each supported minor, at its newest version on the Rapid channel, `tofu apply` of
`e2e/autopilot/` creates an Autopilot cluster (`enable_autopilot = true`, `allow_net_admin = true`),
a plan right after must be empty, Kubernetes conformance passes (Sonobuoy quick mode, its `e2e`
plugin only, since Autopilot refuses the privileged `systemd-logs` DaemonSet, judged as
`just kube-conformance` judges it, with the same runner in `internal/sonobuoytest`, and behind the
Escape guard as there, after the same canary) and `tofu destroy`
leaves no containers. The cluster at the default version's minor also scales a Deployment past
one node, has a privileged pod refused by the Workload restrictions, and installs Istio from its Helm charts with
the proxy's requests left unset: an injected pod runs, and its `istio-proxy` gets Autopilot's
default requests from the resources webhook running again after Istio's injector.

```sh
just autopilot                    # = GROUNDFOG_NET_TESTS=1 go test -tags e2e ./e2e -run '^TestAutopilot$' -count=1 -timeout 45m -v
```

It needs a container runtime, `tofu` on `PATH` and internet access: Sonobuoy, Helm and the Istio
release are downloaded at pinned, checksum-verified versions into `$GROUNDFOG_E2E_CACHE`, and the
nodes pull the Sonobuoy, Kubernetes conformance and Istio images. `just e2e` skips it.

### Client compatibility (SRS 7.1)

`just compat` runs the real clients against a detached instance with only Endpoint
overrides: `gcloud` (storage, pubsub, secrets, iam, dns, compute load balancing and NAT, artifacts,
sql, container), `kubectl` through `gke-gcloud-auth-plugin`, Helm, Docker, `crane`, `ko`, `psql`,
the Cloud SQL Auth Proxy v2 (including automatic IAM authentication) and `dig`. gcloud (with the
`gke-gcloud-auth-plugin` component), kubectl, dig and Docker come from `PATH`; Helm, crane, ko
and the Auth Proxy are downloaded at pinned, checksum-verified versions.

gcloud runs behind the same Escape guard as the OpenTofu acceptance (below), with `NO_PROXY`
covering loopback, because gcloud, unlike Go, proxies loopback too. A gcloud request with no
`CLOUDSDK_API_ENDPOINT_OVERRIDES_*` covering it fails the step and names the missing variable.
gcloud's universe descriptor fetch from `storage.groundfog.invalid` is not counted as an escape.
The `gcloud/escape-guard` subtest lists Pub/Sub topics without the pubsub override, and fails
unless the guard refuses `pubsub.groundfog.invalid`. The other clients run without the guard: they
either stay on loopback or reach the internet on purpose.

The `java` subtests (IF-008) build a Maven project in `compat/sdk/java/`, pinned to one
`libraries-bom`, with `java` (JDK 25) and `mvn` from `PATH`. They create a bucket, write, read,
list and delete a binary object with the Cloud Storage library, and publish a message with an
attribute that the Pub/Sub library's streaming-pull `Subscriber` receives and acks. The probe's
JVM runs behind the Escape guard through `JAVA_TOOL_OPTIONS`, since the JVM ignores
`HTTPS_PROXY`. A canary run without the overrides fails unless the guard refuses
`storage.googleapis.com` and `pubsub.groundfog.invalid`. `GROUNDFOG_COMPAT_REQUIRE=1`, which the Linux
CI jobs set, fails a test whose client toolchain is missing instead of skipping it.

### Conformance suite (SRS 11.1, ADR 0023)

The Conformance suite in `conformance/` checks Faithful behaviour against GCP. Its tests use only
public GCP APIs through the official Go client libraries, so one test body runs against either
target. Each test drives a resource through create, get, list, update and delete, gets one that
doesn't exist and creates one whose name is taken, for Cloud Storage buckets and objects (plus a
precondition failure), Pub/Sub topics and subscriptions (plus a publish and pull), Secret Manager
secrets and versions (access, disable, destroy), Cloud DNS managed zones and record-set changes,
Artifact Registry repositories, and IAM service accounts and the IAM policies of a bucket and a topic.

```sh
just conformance                  # compare mode: = go test -tags conformance ./conformance -v
GROUNDFOG_CONFORMANCE_PROJECT=my-sandbox just conformance-record   # record mode, real GCP
```

- **Compare mode** (the default; CI runs it on `ubuntu-26.04` and `ubuntu-26.04-arm`) runs each
  test against an in-process Instance behind the Escape guard, with no credentials, and compares
  every response with the test's Recording. Any difference is a Mismatch and fails the test with
  the field's JSON path. A test with no Recording skips and says to run `just conformance-record`.
- **Record mode** (`GROUNDFOG_CONFORMANCE_RECORD=1`, which `just conformance-record` sets) runs the
  tests against the project in `GROUNDFOG_CONFORMANCE_PROJECT` with Application Default Credentials and
  writes the Recordings. It first sweeps resources that earlier runs left more than 24 hours ago.
  Resource names carry a per-run suffix, resources are labelled `groundfog-conformance`, and each test
  deletes what it creates.

A Recording is `conformance/testdata/<product>/<TestName>.json`: the test's exchanges in order,
each with the request's method, path and body (never compared) and the response's HTTP status or
gRPC code and body. Responses are captured at the wire and normalised the same way on both targets:
generated IDs become placeholders that stay consistent within a test (`<id:1>`), timestamps become
`<timestamp>`, etags become `<etag:n>`, and the project, project number, run suffix and URL hosts
become `<project>`, `<project-number>`, `<suffix>` and `<host>`. Errors are compared by status or
code, reason and field violations, not by message. The `conformance` package's doc comment has the
full rules.

### Kubernetes conformance (SRS 11.1)

`just kube-conformance` starts an ephemeral instance with GKE, reads the supported versions from
`gcloud container get-server-config` and, for each minor at its newest patch, one at a time,
creates a one-node Standard cluster with `gcloud container clusters create --cluster-version`,
checks its `currentMasterVersion`, runs Sonobuoy's quick mode (its `e2e` plugin only, as on
Autopilot, since on a Standard cluster `systemd-logs` would only gather node journals; with
`--kubernetes-version` set from the GKE version rather than k3s's `+k3s1` server version, and
20 minutes to finish), retrieves the results and deletes the cluster. A minor passes when the
plugin's status is `passed` with at least one passed test; `failed`, `unknown`, a timeout, a
plugin that never finished or no test run all fail it. A failed minor logs
`sonobuoy results --mode detailed` (skipped tests left out) and keeps the tarball in
`compat/kube-conformance-results/` (`GROUNDFOG_KUBE_CONFORMANCE_RESULTS` moves it). Adding a
version to the GKE versions table adds its minor here with no test change.

Sonobuoy is downloaded at a pinned, checksum-verified version for `linux/amd64` and
`linux/arm64`; elsewhere, or without a container runtime, the test skips (without a runtime it
fails under `GROUNDFOG_COMPAT_REQUIRE=1`). It also needs gcloud
with `gke-gcloud-auth-plugin` on `PATH`, and the nodes pull the Sonobuoy and Kubernetes
conformance images from the internet. Sonobuoy runs behind the Escape guard (below), with
`NO_PROXY` covering loopback and the cluster's Public endpoint, so any other host it reaches fails the
test, named. The `escape-guard` subtest points Sonobuoy at `kube-conformance.groundfog.invalid` and
fails unless the guard refuses it. `just compat` skips it.

### OpenTofu acceptance (SRS 11.1, IF-001)

`just tofu` applies each module in `compat/tofu/` (one per service area: IAM, Storage, Pub/Sub,
DNS, VPC networking, load balancing and CDN, Certificate Manager, Cloud SQL, GKE Standard and
Autopilot, Artifact Registry), plans again expecting no changes, destroys it and checks the
state is empty. It does this with the `google` and `google-beta` providers, each at the latest
release of the current and the previous minor (looked up in the OpenTofu registry), against a
detached instance whose provider block is `groundfog tofu-provider` output. `GROUNDFOG_TOFU_PROVIDERS` narrows the matrix
(`google-beta`, `google@8.6.0`, `google@8.6.0,google-beta@8.5.0`) and `GROUNDFOG_TOFU_MODULES`
the modules (`lb,dns`). The resource types each module must declare are listed in
`compat/tofu_test.go`; that list is the supported surface. It needs `tofu` on `PATH` and, for
Cloud SQL and GKE, a container runtime.

`tofu plan`, `apply` and `destroy` run behind an Escape guard: `HTTPS_PROXY` and `HTTP_PROXY`
point at an in-test proxy that refuses every request that would leave the machine. Each refused
host fails the module, and the error names it. The instance listens on loopback, which Go
never proxies and `NO_PROXY` exempts. `tofu init` runs without the guard so it can still download providers. An
`escape-guard` subtest per provider plans a data source whose `dns_custom_endpoint` is removed
from the provider block, and fails unless the guard refuses `dns.groundfog.invalid`. The Reference
stack's OpenTofu runs use the same guard.

`groundfog tofu-provider --beta` also prints a `provider "google-beta"` block for modules that use
`provider = google-beta`. It has the same Endpoint overrides, except that container's is
`/container/v1beta1/`. It is opt-in because a `google-beta` block makes OpenTofu require the
`hashicorp/google-beta` provider.

Both blocks set `universe_domain = "groundfog.invalid"`. Without it, the provider looks up the
caller's email at `openidconnect.googleapis.com` every time it is configured. No Endpoint
override covers that URL, so each run calls Google, or stalls for about 10 minutes when there is no DNS.
An API that the block gives no Endpoint override is addressed as `<api>.groundfog.invalid`, which never
resolves, so the call fails instead of reaching Google. Providers older than 7.2 still make the
lookup. Upgrade them, or set `HTTPS_PROXY` to an address that refuses connections.

Pointing gcloud at an instance needs nothing beyond `eval "$(groundfog env)"` plus a token: for
example `echo owner > /tmp/tok; export CLOUDSDK_AUTH_ACCESS_TOKEN_FILE=/tmp/tok`. Registry
clients log in to `$GROUNDFOG_REGISTRY` as `oauth2accesstoken` with `gcloud auth print-access-token`.
They need not log in at all: on that loopback address a request without credentials, or with the
`owner` token, is the Default principal at every IAM enforcement level, `enforce` included, as on
the API gateway, so `crane`, `oras`, `trivy`, `helm` and `docker` work as they are. Credentials that
are sent but fail, an Authorization header in a scheme other than Basic or Bearer included, are
refused under `enforce`. The `--ar-bind` and `--gfe-bind` listeners still
need credentials, and so, under `enforce`, do GKE pods and Build steps (ADR 0092).
That address works for a VM runtime's own `docker push` too, through the Registry relay (see
"Container runtime"), or on a Containerized Instance through its Published registry port (see
"Container image").

`groundfog env` also sets `CLOUDSDK_CORE_UNIVERSE_DOMAIN=groundfog.invalid`, in Host mode too. A gcloud
API with no `CLOUDSDK_API_ENDPOINT_OVERRIDES_<API>` then goes to `<api>.groundfog.invalid`, which
never resolves, so the command fails instead of reaching Google. gcloud also refuses credentials
stored for Google (`gcloud auth login`, or a key from real Google) with a universe mismatch
error, so they are never sent to the instance; use the token file above, or a key the emulator
issued. Outside Google's universe gcloud behaves differently in a few places:

- `gcloud compute images list` and `gcloud compute instances create` without `--image*` flags fail
  looking up the universe descriptor at `storage.groundfog.invalid`. Pass `--no-standard-images`, or
  `--image-family` with `--image-project`.
- `gcloud storage buckets create` requires `--location`.
- `gcloud storage sign-url` needs `--path-style-url`, and a key the emulator issued
  (`--private-key-file`). It signs for the XML API at `CLOUDSDK_STORAGE_GS_XML_ENDPOINT_URL`,
  which `groundfog env` sets to the API gateway. Without the flag it puts the bucket name in front of
  the gateway's IP address.

`groundfog env --no-universe` leaves that variable out, for a shell that also points gcloud at Google
with stored credentials.

For the client libraries, `groundfog env` sets `GOOGLE_CLOUD_UNIVERSE_DOMAIN=groundfog.invalid` (which
`--no-universe` keeps). A Go client, or a generated gRPC client such as Pub/Sub in Python or Node,
then sends an API with no endpoint override to `<api>.groundfog.invalid` instead of Google. The Python
and Node Cloud Storage clients ignore the variable, so they need the Cloud Storage port that
`STORAGE_EMULATOR_HOST` names, with a scheme, which `groundfog env` leaves out:

- Python: `STORAGE_EMULATOR_HOST=http://$STORAGE_EMULATOR_HOST`.
- Node: `new Storage({apiEndpoint: 'http://' + host})`, with `STORAGE_EMULATOR_HOST` unset before
  the client is made. The Node client sends JSON API calls to the variable as it is, without
  `/storage/v1`, so no value of it works.

The Java Cloud Storage client ignores `STORAGE_EMULATOR_HOST`. From google-cloud-storage 2.80.0
(`libraries-bom` 26.95.0) it follows the variable and goes to the unresolvable
`storage.groundfog.invalid`; before that it ignores the variable too and goes to
`storage.googleapis.com`. Either way, pass the emulator host yourself:
`StorageOptions.newBuilder().setHost("http://" + System.getenv("STORAGE_EMULATOR_HOST"))`. Its ADC
(the metadata server, or the key `groundfog env` names) is in the Invalid universe, so it needs no
other change.

`groundfog env` also sets `GOOGLE_API_USE_MTLS_ENDPOINT=never`, which `--no-universe` keeps. In
`always` mode, or when a client certificate is found, a Go client dials a hard-coded
`<api>.mtls.googleapis.com`, which the universe does not change. If you set
`GOOGLE_API_USE_MTLS_ENDPOINT=always` after `eval "$(groundfog env)"`, a Go client for an API with no
endpoint override reaches Google. The Python client libraries refuse mTLS outside Google's
universe, so they fail instead. The Node client libraries build the mTLS host from the universe,
so in `always` mode they stay on the unresolvable `<api>.groundfog.invalid`, and with
`GOOGLE_API_USE_CLIENT_CERTIFICATE=true` they refuse mTLS outside Google's universe.

Service-account keys the emulator issues say `"universe_domain": "groundfog.invalid"`. A Go client
that loads one needs `GOOGLE_CLOUD_UNIVERSE_DOMAIN=groundfog.invalid`, even outside a `groundfog env`
shell; without it the first request fails with a universe mismatch. With it, Go clients sign their
own JWTs from the key instead of calling its `token_uri`, which the instance also accepts. Some
clients compare the key with Google's universe whatever the variable says:

- Python Cloud Storage with credentials passed explicitly: pass
  `client_options={"universe_domain": "groundfog.invalid"}`.
- Node Pub/Sub before google-gax 6.18.0, including with `PUBSUB_EMULATOR_HOST`: pass
  `universeDomain: 'groundfog.invalid'` with `emulatorMode: true`, since any `universeDomain`
  otherwise turns emulator mode off. From 6.18.0 it compares the key with
  `GOOGLE_CLOUD_UNIVERSE_DOMAIN`, and with `PUBSUB_EMULATOR_HOST` not at all, so it needs no change.
- Java Pub/Sub on the plaintext `PUBSUB_EMULATOR_HOST` channel the emulator docs describe:
  grpc-java sends no credentials over plaintext, and gax compares `NoCredentialsProvider` with
  Google's universe. Next to `setCredentialsProvider(NoCredentialsProvider.create())`, call
  `setUniverseDomain("googleapis.com")` on each settings builder, `Publisher` and `Subscriber`.
- An OpenTofu `provider "google"` block that loads a key: set `universe_domain = "groundfog.invalid"`,
  as the `groundfog tofu-provider` blocks do.

The metadata server that `groundfog env` points host processes at is in the Invalid universe too.
Python google-auth otherwise looks up each account's Regional Access Boundary at
`iamcredentials.googleapis.com`, which no Endpoint override covers (ADR 0009). ADC through it
needs nothing else, except that Python Cloud Storage with those credentials passed explicitly
needs the same `client_options` as an emulator key. In GKE pods the metadata server stays in
Google's universe, and the instance answers the lookup. On a machine where someone ran
`gcloud auth application-default login`, ADC uses a key instead, as below.

Credentials the instance did not issue, such as a key from real Google or gcloud's
application-default login, send their token requests to `oauth2.googleapis.com`. Go HTTP clients,
Python Cloud Storage with credentials passed explicitly and the Node REST fallback fetch a token
before they check the universe, so that request reaches Google even when every API has an
endpoint override. ADC finds gcloud's `application_default_credentials.json` before the metadata
server, so when it exists and `GOOGLE_APPLICATION_CREDENTIALS` is unset, `groundfog env` exports
`GOOGLE_APPLICATION_CREDENTIALS` pointing at an emulator key for the metadata server's service
account (ADR 0010). It never overrides a `GOOGLE_APPLICATION_CREDENTIALS` you set, but it warns,
as `groundfog doctor` does, when that file is not in the Invalid universe. In host mode those token
requests reach the instance instead, which refuses a refresh token Google issued (one starting
`1//`, or sent with gcloud's application-default client ID) with 400 `invalid_grant` rather than
taking it as the default Principal.

The Cloud SQL Auth Proxy v2 puts a static `--token` in Google's universe, so in a `groundfog env`
shell it refuses the token with a universe mismatch. Its `--universe-domain` cannot go with
`--sqladmin-api-endpoint`, so run it with `GOOGLE_CLOUD_UNIVERSE_DOMAIN=` or with
`--credentials-file` and an emulator key.

## Development

```sh
just agent         # the Sidecar agent, bin/groundfog-linux-<arch> (needed off linux)
just vet race      # gofmt, vet, tests with -race
just fuzz          # each Go fuzz test for 30s (`just fuzz 5m`); their seeds run with the tests (ADR 0098)
just release       # static binaries for linux/darwin/windows × amd64/arm64, with the Web console
just cross         # the same binaries without building the console (no Node.js)
just cross-host    # only this host's binary, dist/groundfog-<os>-<arch>[.exe]
just vulncheck     # govulncheck: vulnerabilities the Go code calls
just licence-check # dependency licences against SRS 2.4.2 (Trivy)
just image-scan groundfog:check  # fixable HIGH/CRITICAL in a built image (Trivy)
```

The scans (ADR 0090) let a finding pass only through a scan exception in `.govulncheck-allow.json`,
`.trivyignore.yaml` or `.licence-exceptions.json` that names an issue and an expiry date. The Trivy recipes also need the
Trivy version `.github/install-trivy.sh` pins, which that script installs on Linux and macOS.

The recipes in the `justfile` need just 1.56.0 or later (brew, winget, scoop, or
`cargo install just`), and only the tools each recipe calls (go, git, pnpm, docker, npm); `just
doctor` checks them. They run from any shell: on Windows just runs them in Windows PowerShell,
with no Git Bash or other POSIX tools (ADR 0061). Their logic lives in `internal/devtool`. `just
build` writes `bin/groundfog.exe` on Windows. `just race` needs a C compiler for cgo. Recipes take
arguments in order: `just release v1.2.3`, `just generate latest`.

The Web console (`console/`) is Vite + React + TypeScript; `console/embed.go` embeds its
`dist/`. With Node.js 26 and pnpm:

```sh
bin/groundfog start                       # in one terminal
cd console && pnpm install && pnpm dev # /console/ with hot reload; other paths go to the API gateway
                                       # (GROUNDFOG_GATEWAY, default 127.0.0.1:4562)
pnpm lint && pnpm typecheck && pnpm test
pnpm gen:api                           # after editing internal/admin/openapi.yaml
just console-e2e                       # Playwright on Chromium, Firefox and WebKit
```

Each Service is an isolated package implementing `emu.Service`
(`internal/emu/emu.go`); cross-service contracts live in `internal/emu/xservice.go`.

API route tables and field-behaviour validation (REQUIRED, OUTPUT_ONLY, IMMUTABLE) are
generated into `internal/apidef` from the googleapis commit pinned in
`internal/apidef/apis.yaml` and from the discovery documents of the `google.golang.org/api`
version in `go.mod`. gRPC services get REST through `internal/transcode`, and the API gateway
checks every gRPC request against the generated tables. After a version bump, regenerate:

```sh
just generate                     # after go get google.golang.org/api@... or editing apis.yaml
just generate latest              # move the googleapis pin to master, then regenerate
go test ./internal/apidef         # TestDrift: the pin and the Go modules must agree
```

Annotations a real API doesn't enforce go in the `relax` lists of `apis.yaml`, each with its reason.

Licensed under Apache-2.0.

Not affiliated with or endorsed by Google LLC. Google Cloud, GCP, GKE, BigQuery and related marks
are trademarks of Google LLC. Kubernetes is a registered trademark of The Linux Foundation.
