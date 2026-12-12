# groundfog

A single Go binary that emulates Google Cloud on a workstation or in CI, so the same OpenTofu
modules, client SDKs and application code that target GCP run unmodified except for endpoint
overrides. This image runs it in a container.

- Documentation: [groundfog.dev](https://groundfog.dev)
- Source and issues: [github.com/groundfog-dev/groundfog](https://github.com/groundfog-dev/groundfog)
- Licence: [Apache 2.0](https://github.com/groundfog-dev/groundfog/blob/main/LICENSE)

groundfog was called **gcpemu** up to v0.19.2. See "Formerly gcpemu" below.

## What it emulates

| Area | Highlights |
| --- | --- |
| IAM | Service accounts and keys, roles, policies with conditions, deny policies, OAuth2 token endpoint, metadata server, Workload Identity Federation |
| Cloud Storage | JSON and XML APIs, resumable uploads, V4 signed URLs, notifications, lifecycle, HMAC |
| Pub/Sub | gRPC and REST, streaming pull, ordering, dead-letter topics, filters, push, exactly-once, schemas |
| Secret Manager | Global and regional secrets, versions and aliases, expiry, rotation notifications |
| Cloud DNS | Zones, record sets, response policies, an authoritative DNS server |
| Artifact Registry | Repositories API and an OCI registry, with pull-through, remote and virtual repositories |
| Compute networking | Networks, subnetworks, firewalls, routes, addresses, routers, NEGs |
| Cloud NAT | Router NAT configs driving a NAT egress proxy |
| Cloud SQL | Real PostgreSQL 14–18 containers, the Auth Proxy connector, IAM DB auth, backups, point-in-time clone |
| GKE | Real k3s clusters, node pools, Workload Identity, Ingress and Gateway API controllers |
| Application Load Balancer | Forwarding rules, URL maps, backend services and buckets, mTLS, health checks |
| Cloud CDN | Cache modes, keys, TTLs, signed URLs and cookies, invalidation |
| Cloud Build | Builds and triggers, steps run as containers |
| Certificate Manager | Self-managed and managed certificates from the local CA, maps, trust configs |

A Web console, served by the API gateway at `/console/`, shows and operates all of them. See
[Coverage](https://groundfog.dev/reference/coverage/) for the details of each.

## Quick start

```sh
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 \
  -v groundfog:/data groundfog/groundfog:0
docker exec groundfog /groundfog status
```

In PowerShell, continue lines with a backtick instead of `\`:

```powershell
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 `
  -v groundfog:/data groundfog/groundfog:0
docker exec groundfog /groundfog status
```

Then point clients at the published ports:

```sh
export STORAGE_EMULATOR_HOST=http://localhost:4443
export PUBSUB_EMULATOR_HOST=localhost:8085
```

`docker logs groundfog` prints the Web console's URL, with the admin token it needs.

### As a GitHub Actions service container

The job waits for the image's health check before its steps run:

```yaml
services:
  groundfog:
    image: groundfog/groundfog:0
    ports: ["4562:4562", "4443:4443", "8085:8085"]
env:
  STORAGE_EMULATOR_HOST: http://localhost:4443
  PUBSUB_EMULATOR_HOST: localhost:8085
```

## Tags

Each release is a multi-arch image for `linux/amd64` and `linux/arm64`, tagged:

| Tag | Moves to |
| --- | --- |
| `X.Y.Z` | Never moves: that exact release |
| `X.Y` | The newest patch release of `X.Y` |
| `X` | The newest release of major version `X` |
| `latest` | The newest release |

A prerelease, such as `0.21.0-rc.1`, gets only its exact version tag. Pin `X.Y.Z` (or a digest)
for reproducible builds, or `X` to follow compatible releases.

The same image is published at `ghcr.io/groundfog-dev/groundfog`.

## Ports

| Port | Serves |
| --- | --- |
| `4562` | API gateway: every control-plane API (REST and gRPC), the admin API and the Web console |
| `4443` | Cloud Storage |
| `8085` | Pub/Sub |
| `4561` | Artifact Registry (OCI registry) |
| `5353` (TCP and UDP) | Cloud DNS |
| `8988` | Metadata server |

Publish only the ports your clients use. To push images to the registry from the host, publish
`4561` at the same host port (`-p 127.0.0.1:4561:4561`).

## Data and configuration

- **State** lives in `/data`, including the instance's CA. Mount a volume there to keep it across
  containers, or set `GROUNDFOG_EPHEMERAL=true` to start empty every time.
- **Binding**: the image listens on `0.0.0.0` (`GROUNDFOG_BIND`) at IAM enforcement level
  `audit`, so requests IAM would refuse are logged, not denied.
- **Health**: the container reports healthy once every Service is ready
  (`groundfog status --ready`).
- **User**: the image is distroless and runs as a non-root user.
- **Settings** come from flags (after `start` in the `docker run` line), `GROUNDFOG_*`
  environment variables or `groundfog.yaml`, in that order. See
  [Configuration](https://groundfog.dev/reference/configuration/).

## Admin token and Web console

Because the image doesn't bind only loopback, the admin API and the Web console need the admin
token:

- `docker logs groundfog` shows the console URL, token included.
- `docker exec groundfog /groundfog admin token` prints the token.
- `-e GROUNDFOG_ADMIN_TOKEN=...` sets it yourself.

The control-plane APIs on the other ports don't need it, so publish them only on interfaces you
trust, such as `-p 127.0.0.1:4443:4443`.

## Cloud SQL, GKE and Cloud NAT

These Services start containers of their own, so they need the host's Docker socket. Without it,
the image starts every other Service and logs which ones it skipped. With the socket, the emulator
stays non-root, and needs only the socket's group:

```sh
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add "$(docker run --rm -v /var/run/docker.sock:/s busybox:1.38 stat -c %g /s)" \
  groundfog/groundfog:0 start --ephemeral
```

The `--group-add` line works the same from bash, zsh and PowerShell (continue lines with a backtick
there). Podman works through its own socket, on a best-effort basis. See
[Container image](https://groundfog.dev/guides/running/container-image/) for Podman, SELinux,
Git Bash, reaching Cloud SQL instances and GKE clusters from the host, and serving load balancers.

## Trusting the CA on the host

The container makes its own CA in `/data`, which the host doesn't trust, so HTTPS from the host to
load balancers and the Google front end fails verification until you trust it. Print the
certificate and install it with the native `groundfog` binary on the host:

```sh
docker exec groundfog /groundfog ca print > groundfog-ca.pem
groundfog --instance container ca install --cert groundfog-ca.pem
```

Keep `groundfog-ca.pem`, and before you remove the container or its volume, remove the trust:

```sh
groundfog --instance container ca uninstall --cert groundfog-ca.pem
```

To trust it for one client only, use `curl --cacert groundfog-ca.pem` or
`SSL_CERT_FILE=groundfog-ca.pem`. A persistent `/data` volume keeps the same CA across containers.

## Platform notes

- **Linux containers only.** The image, k3s and PostgreSQL are Linux-only. On Docker Desktop for
  Windows, choose "Switch to Linux containers" first; otherwise `docker run` fails with "no
  matching manifest".
- **`docker exec groundfog /groundfog doctor`** checks the container. Host-only checks, such as CA
  trust, come back as notes, and every fix names a `docker run` flag or a host command.
- **LAN access.** The `--lb-bind`, `--gke-bind`, `--ar-bind`, `--gfe-bind`, `--sql-bind` and
  `--link-bind` flags serve the LAN only from the host's network. On Linux, run the image with
  `--network host`. On Docker Desktop or a Podman machine, use the native binary instead.
  Publishing a port on a LAN address doesn't replace them, because the published ports don't
  require credentials.

## Verifying the image

Each release signs the image by digest with keyless cosign, in both registries. Replace `X.Y.Z`
with the version:

```sh
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  docker.io/groundfog/groundfog:X.Y.Z
```

Each image also carries an SBOM and SLSA provenance attestation. See
[Verify a release](https://groundfog.dev/get-started/verify-a-release/) for the
binaries.

## Formerly gcpemu

Releases up to and including v0.19.2 were published as `docker.io/linuxuser586/gcpemu` and
`ghcr.io/linuxuser586/gcpemu`. Those tags stay pullable and verify with the same `cosign verify`
command, but nothing new is pushed there.

Upgrading from gcpemu means more than a new image name. Environment variables change from
`GCPEMU_*` to `GROUNDFOG_*`, with no aliases, and the binary inside the image is now
`/groundfog`. The
[v0.20.0 release notes](https://github.com/groundfog-dev/groundfog/releases/tag/v0.20.0) list
every change.

## Related image

[`groundfog/groundfog-echo`](https://hub.docker.com/r/groundfog/groundfog-echo) is the
Conformance suite's test backend. You only need it to run that suite.
