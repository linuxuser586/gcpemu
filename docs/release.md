# Release checklist

CI runs the VM relay path on Linux (the `vm-relay` job, `GROUNDFOG_VM_RELAY=1`), but hosted macOS
runners have no container runtime, and hosted Windows runners run only Windows containers.
Before tagging `vX.Y.Z`, run the Pre-release host checks below on macOS and on Windows.

## Before tagging

Run `just vulncheck` on the commit to be tagged, right before tagging. The release job runs it
first, and a Go or module fix published since the last CI run can stop the release.

A pushed tag is permanent: proxy.golang.org caches a module version within minutes, and the Go
checksum database records it. Never move or reuse a pushed tag. If its release fails, fix the cause
and release under the next patch tag.

## Release notes

The release lists the merged pull requests on its own. For a release that users need to act on,
commit `docs/releases/vX.Y.Z.md` before tagging: the workflow puts it above that list. Start it
from [`docs/releases/TEMPLATE.md`](releases/TEMPLATE.md), which ends with the trademark notice
every release's notes carry.

## Image readiness check

Before it pushes any image tag, the release workflow checks each platform's image natively: the
amd64 image on an amd64 runner and the arm64 image on an arm64 runner. Each is built from the
release's binaries and run with its runner's Docker socket, and must report healthy within 120
seconds. If either doesn't, the GitHub release and its binaries stay published, but neither Docker
Hub nor GHCR gets any of that release's tags, `latest` included. The failing job prints the
container's logs and its last health-check output. Fix the cause and release it under a new patch
tag.

To run the check locally after `just release`, on a host with Docker, Go and just, for the host's architecture:

```sh
docker build --build-arg TARGETARCH="$(go env GOARCH)" -t groundfog:check -f Dockerfile dist && just image-check groundfog:check
```

## Image scan

The same jobs, and their groundfog-echo counterparts, then scan the image with Trivy (ADR 0090): a
HIGH or CRITICAL vulnerability that has a fix stops the push, just as a failed readiness check
does. A stdlib vulnerability in the Go binaries is the usual cause, fixed by moving go.mod's
`toolchain`. If the fix has to wait, add the CVE to `.trivyignore.yaml` with an issue and an
expiry date, then re-run the failed jobs. To scan locally, with the Trivy that
`.github/install-trivy.sh` pins on PATH:

```sh
just image-scan groundfog:check
```

## Echo image

Each release also publishes `docker.io/groundfog/groundfog-echo`, the Conformance suite's test
backend (#862), for amd64 and arm64. Its binaries are built once, in the `echo-dist` job into
`dist-echo/`, so they aren't in the GitHub release, and it runs only once the release job has
published. Before pushing, `echo-image-check` runs each platform's image on its own runner and
checks that it answers on `PORT`; if either fails, the image isn't pushed, and the rest of the
release is unaffected. Re-run the failed jobs once the cause is fixed.

The first release that pushes it creates the Docker Hub repository. If the account makes new
repositories private, make it public, or Cloud Run on GCP can't pull it.

To run the check locally, on a host with Docker and Go, for the host's architecture:

```sh
just echo-dist && docker build --build-arg TARGETARCH="$(go env GOARCH)" -t groundfog-echo:check -f cmd/groundfog-echo/Dockerfile dist-echo && just echo-image-check groundfog-echo:check
```

## Docker Hub overviews

After signing, each image job sets its Docker Hub repository's overview and short description from
`docs/dockerhub/groundfog.md` and `docs/dockerhub/groundfog-echo.md` (#1335), so edit those files,
not the Docker Hub page: the next release overwrites it. The step logs in as `DOCKERHUB_USERNAME`
with `DOCKERHUB_DESCRIPTION_TOKEN`, a Docker Hub personal access token with the Read, Write,
Delete scope, which `peter-evans/dockerhub-description` documents as required; the push keeps
`DOCKERHUB_TOKEN`, which needs no Delete. If the step fails, the images are already pushed and
signed: fix the token and re-run the job, or paste the file into Docker Hub by hand.

## Signing

The release job signs `SHA256SUMS` with keyless cosign (`SHA256SUMS.sigstore.json`), writes an
SPDX SBOM for each binary (`groundfog-<os>-<arch>.spdx.json`), and records SLSA provenance and the
SBOM as GitHub attestations for each binary, all before it publishes anything. If any of those
steps fails, there is no GitHub release. Re-run the workflow once
the cause is fixed, or, if the fix needs a code change, release it under a new patch tag.

The image job signs the pushed manifest list by digest, in Docker Hub and in GHCR, right after the
push. If signing fails, the tags are already pushed but unsigned, and `cosign verify` fails for
them until the job is re-run. Re-run the image job on its own: it pushes the tags again and signs
the digest they then name. Re-running it is safe even after a partial signing.

The signer is `https://github.com/groundfog-dev/groundfog/.github/workflows/release.yml@refs/tags/vX.Y.Z`
with issuer `https://token.actions.githubusercontent.com`. Releases up to v0.19.2, made as gcpemu
before the repository moved from `linuxuser586/gcpemu` (ADR 0104), keep their signer
`https://github.com/linuxuser586/gcpemu/.github/workflows/release.yml@refs/tags/vX.Y.Z`. Every
cosign check below, and setup-groundfog, accepts either owner. Attestations belong to the
repository that made them, and those made before the move stay stored under the old owner
(#1307). To verify a release, with
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/) and the
[GitHub CLI](https://cli.github.com/), in a directory holding the downloaded `SHA256SUMS`,
`SHA256SUMS.sigstore.json` and binaries:

```sh
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify groundfog-linux-amd64 --repo groundfog-dev/groundfog
gh attestation verify groundfog-linux-amd64 --repo groundfog-dev/groundfog --predicate-type https://spdx.dev/Document/v2.3
```

The last command checks the SBOM attestation rather than the provenance. The release also
attaches the provenance as `groundfog.intoto.jsonl` (#1318), so it verifies without looking the
attestation up, with the identity it was made under whatever happens to the repository:

```sh
gh attestation verify groundfog-linux-amd64 --bundle groundfog.intoto.jsonl --repo groundfog-dev/groundfog
```

A gcpemu release (up to v0.19.2) has `gcpemu-<os>-<arch>` binaries and `gcpemu.intoto.jsonl`.
Online, its attestations are found only under the old owner, with `--owner linuxuser586`
(optionally `--signer-repo linuxuser586/gcpemu`); offline, its bundle verifies with
`--repo linuxuser586/gcpemu`:

```sh
gh attestation verify gcpemu-linux-amd64 --owner linuxuser586
gh attestation verify gcpemu-linux-amd64 --owner linuxuser586 --predicate-type https://spdx.dev/Document/v2.3
gh attestation verify gcpemu-linux-amd64 --bundle gcpemu.intoto.jsonl --repo linuxuser586/gcpemu
```

That still downloads Sigstore's trusted root. To verify on a machine with no network, save it
beforehand with `gh attestation trusted-root > trusted_root.jsonl` and add
`--custom-trusted-root trusted_root.jsonl`.

Releases before v0.10.0-rc.2 predate signing and attestations: they have only `SHA256SUMS`, with
no `SHA256SUMS.sigstore.json`, SBOM, provenance or `gcpemu.intoto.jsonl`. The releases from
v0.10.0-rc.2 to v0.18.0 were published before the workflow attached the file, so they got it
afterwards from their attestations, with
`go run ./internal/devtool provenance-bundle <tag> gcpemu.intoto.jsonl` and `gh release upload`.

For the image (replace `X.Y.Z` with the version):

```sh
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com docker.io/groundfog/groundfog:X.Y.Z
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com ghcr.io/groundfog-dev/groundfog:X.Y.Z
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com docker.io/groundfog/groundfog-echo:X.Y.Z
```

The images of releases up to v0.19.2 are `docker.io/linuxuser586/gcpemu`,
`ghcr.io/linuxuser586/gcpemu` and `docker.io/linuxuser586/gcpemu-echo`. They verify with the same
identity, and get no further pushes.

## Site and the groundfog.dev module path

`groundfog.dev` is the Go module path, so `go get groundfog.dev/...` works only while the
site's root page and 404 page serve its `go-import` tag (#1298). The `site` workflow
(`.github/workflows/site.yml`) deploys `site/` to GitHub Pages at each release tag that is not a
prerelease, then checks `groundfog.dev/?go-get=1` and a missing page for the tag. It runs only
when the repository is owned by `groundfog-dev`: the domain is verified at that organization
(`groundfog-dev` → Settings → Pages), and GitHub lets only the verifying owner's repositories
publish to it, so a fork's tags skip the site.

Set up once, before the first groundfog release:

1. DNS for the apex `groundfog.dev`: `A` records to `185.199.108.153`, `185.199.109.153`,
   `185.199.110.153` and `185.199.111.153`, and `AAAA` records to `2606:50c0:8000::153`,
   `2606:50c0:8001::153`, `2606:50c0:8002::153` and `2606:50c0:8003::153`.
2. Settings → Pages: source **GitHub Actions**, custom domain `groundfog.dev`, then **Enforce
   HTTPS** once the certificate is issued.
3. Settings → Environments → `github-pages` → Deployment branches and tags: add the tag rule
   `v*.*.*`. Pages allows only the default branch, so without it a tag's deploy is refused.
4. Run the `site` workflow by hand with `ref` set to `main`, since no release tag holds `site/`
   yet, and wait for its verify job to pass. A tag's site deploy runs beside its release, so
   the tag must already be served when the first groundfog release goes out.

After that, a manual run with `ref` empty redeploys the latest release tag. Once `go.mod` declares
`module groundfog.dev`, the verify job also runs `go list -m groundfog.dev@latest`.

## Pre-release host checks

Run `just prerelease` on macOS (Apple Silicon) and on Windows from a clean checkout of the commit
to be tagged. It runs every check below on each runtime, one after the other, through its docker
context, and confirms each choice with `groundfog doctor`. By default it checks the Required runtimes:
**Docker Desktop** (`desktop-linux`) and **Colima** (`colima`) on macOS, and **Docker Desktop** in
Linux-containers mode on Windows. A Required runtime that isn't installed or running fails the run.
Each runtime's VM needs 8 GiB of memory for the Reference stack (Colima's and Podman machine's
default 2 GiB runs out): one with less than 7 GiB as `docker info` reports it fails setup if
Required and is skipped otherwise, and a note under the table says why and how to give it more. OrbStack and Podman machine are best-effort: name them
when one is at hand, and a release doesn't wait for them:

```sh
just prerelease desktop-linux,colima,orbstack
```

It ends with a table of runtime × check (pass, fail or skip) and each runtime's version, which it
also writes to `dist/prerelease-<os>-<commit>.md`. Put it in the release PR. Each check's output,
setup's too, is saved to `dist/prerelease-<os>-<commit>/<runtime>/<check>.log`, and a `fail` cell
or a note under the table links to its log, so a failure needs no rerun to read. A check that's
skipped didn't run: only the checks that depend on the host say why they skip, such as 5432 or 53
being taken on Windows.

The real `gcloud`, `kubectl` and, on Windows, `cloud-sql-proxy` drive the emulator. The checks
connect to PostgreSQL and HTTP themselves, so `psql` and `curl` aren't needed. Each check runs
its own Ephemeral Instance, or uses its own names in the container, and cleans up after itself
even when it fails.

### macOS

Needs `go`, `just`, `docker`, `gcloud` with `gke-gcloud-auth-plugin`, `kubectl`, and OpenTofu for
the Reference stack. `just prerelease` builds `bin/groundfog` and asks for your password once
(`sudo -v`) for `groundfog loopback install` and `groundfog dns install`.

1. **Reference stack:** `just e2e`. The Reference stack and the Containerized Instance tests pass,
   and the Reference stack finishes within its 10-minute budget. See "Reference stack (SRS 11.2)"
   in the README.
2. **Two Cloud SQL instances at once:** with the loopback aliases installed (and taken out again
   if the check added them), the instances' `PRIMARY` addresses are different `127.0.0.x`, and
   connections to both on port 5432 answer `select 1` while both are open.
3. **A GKE `LoadBalancer` Service from the host:** the Service's EXTERNAL-IP is a loopback
   address, and nginx answers at `GROUNDFOG_GKE_LB_DEFAULT_WEB_80` on that address.
4. **VLAN (8021q) support:** the Translated network tests pass on a runtime with VLAN support. On
   one without it they fail with an error that names the runtime and says it has no VLAN
   support, and the check passes too. Any other failure, or a skip, fails the check. The result
   and the runtime's version go into the runtime table under "Container runtime" in the README.
   Commit that change before tagging.
5. **Host attachment:** see below.
6. **Resolver routes:** see below. The names resolve through `dscacheutil -q host -a name`, and
   after `uninstall` the `/etc/resolver` files groundfog wrote are gone.
7. **VM relay:** see below.
8. **Registry relay:** see below.
9. **Containerized Instance registry:** see below. To build the image it also needs Node and pnpm,
   unless `just prerelease <runtimes> <image>` names one already built.

The suite also runs on Linux, but only for the runtimes named on `just prerelease`'s command line, so it can be worked on
with Docker Desktop for Linux. Check 6 changes the host's resolver there only with
`GROUNDFOG_RESOLVER_TESTS=1`.

### Windows (Containerized Instance)

Needs `go`, `just`, `docker`, `gcloud`, `kubectl` and `cloud-sql-proxy`, with or without an
image named: `just prerelease` always builds `bin/groundfog.exe` for the checks that run on the host.
To build the image it also needs Node and pnpm: it runs `just release` and builds `groundfog:rc` from
`dist/`. `just prerelease <runtimes> <image>` uses an image already built instead (name the
runtimes too, e.g. `just prerelease desktop-linux groundfog:rc`). The container publishes
`127.0.0.1:4562`, `127.0.0.1:4561` (the registry) and `127.0.0.1:20000-20019`, so those ports must
be free. With Podman machine, the container also gets `GROUNDFOG_VM_RUNTIME=true`.

1. **Start:** in the container, `doctor` reports the VM-runtime decision as on (Docker Desktop
   recognized) and the loopback-alias decision as on. The API gateway that
   `groundfog env --shell powershell` prints answers the host.
2. **Cloud SQL from the host:** `cloud-sql-proxy`, with the static `--token owner` and without
   `GOOGLE_CLOUD_UNIVERSE_DOMAIN`, serves `select 1`. The instance's `PRIMARY` address is a
   `127.0.0.x` of its own, and while 5432 is free on the host a connection straight to it on 5432
   works too.
3. **A GKE `LoadBalancer` Service from the host:** with the kubeconfig from
   `/container/_emu/kubeconfig`, the Service's EXTERNAL-IP is `127.0.0.1`, and nginx answers at
   `GROUNDFOG_GKE_LB_DEFAULT_WEB_80` on a port of the published range.
4. **A forwarding rule from the host:** a global forwarding rule on port 8080, in front of a
   backend bucket, has `GROUNDFOG_LB_SITE` on `127.0.0.1` and a port of the published range, and
   `index.html` there reads `lb ok`.
5. **Host attachment:** see below. It runs on the host, not in the container.
6. **Resolver routes:** see below. Unlike checks 1–4, it runs an Instance on the host,
   `groundfog.exe`, on the same runtime, with `--port dns=53`, since NRPT can't name a port
   (ADR 0026). The names resolve through `Resolve-DnsName`, and after `uninstall` no NRPT rule
   groundfog wrote is left. `install` and `uninstall` each show a UAC dialog: accept both. When port
   53 is in use on the host (ICS, Hyper-V or WSL's DNS proxy may hold it), the check is skipped and
   says so.
7. **VM relay:** see below. Like checks 5 and 6, it runs on the host, not in the container.
8. **Registry relay:** see below. Like checks 5 to 7, it runs on the host.
9. **Containerized Instance registry:** see below. It uses the container of checks 1–4.

### Host attachment (macOS and Windows)

Check 5 on each runtime runs the Host attachment tests (ADR 0014) with `go test`, against
that runtime: `TestHostAttachmentOffers` and `TestHostAttachmentSurvivesRestart` (a VPC workload
reaches a host listener at its subnetwork's Host address) in `services/compute`, and
`TestHostServices` (host clients reach a cluster's Services at Loopback aliases) in `services/gke`.
On macOS it runs with the Loopback aliases installed, as check 2 does. Any failure fails the check,
and so does a skip: the outward test skips without Loopback aliases, which never happens on Windows.
`TestOfferHeldOnWildcard` runs too and skips on every VM runtime, since the VM relay holds the Host
address.

### Resolver routes (macOS and Windows)

Check 6 on each runtime starts an Ephemeral Instance of its own, `prerelease-dns`, with
Cloud DNS and GKE. It creates a public zone `prerelease.test.` with an A record, and a GKE
ClusterIP Service `web`. Then `groundfog dns install --yes --suffix prerelease.test` adds the Resolver
routes (#608), and the host's resolver answers `www.prerelease.test` with the record's address and
`web.default.svc.cluster.local` with a Loopback alias. `groundfog dns uninstall --yes` takes the routes
away again. The Instance is stopped and its routes uninstalled even when the check fails.

When another Instance already has Resolver routes on the host, `install` refuses, and the check
fails naming that Instance: run `groundfog --instance <name> dns uninstall` for it first. The check
never removes routes it didn't add.

CI runs the same check on Linux (`TestResolverRoutes`, in the `compat` job), through
systemd-resolved and without the GKE Service: after `uninstall`, the `groundfog-dnsN` link and its
routing domains are gone.

### VM relay (macOS and Windows)

CI runs the VM relay's own tests (`internal/vmrelay`) only on Linux, where `GROUNDFOG_VM_RELAY=1`
forces the relay on. Check 7 runs them on each runtime, where the relay is really used (#653).
With `GROUNDFOG_VM_RELAY` cleared, `groundfog doctor` on the host must report the VM relay as on, and not
forced, since every container runtime on macOS and Windows is a VM runtime (ADR 0056): off,
undetermined or forced fails the check. Then every test in the
package runs with `go test` against the runtime, and any failure or skip fails the check.

### Registry relay (macOS and Windows)

On a VM runtime the runtime's own `docker push` runs inside its VM, and reaches an Instance on the
host only through the Registry relay (ADR 0043). CI has no VM runtime, so check 8 is the only push
through one. It starts an Ephemeral Instance with IAM and Artifact Registry on the host, creates a
Docker repository with `gcloud`, waits until `groundfog doctor` reports the Registry relay running,
requires it to report the VM relay's inward path round-tripping (#1381),
then tags `busybox:1.38` as `$GROUNDFOG_REGISTRY/us-central1-docker.pkg.dev/prerelease/relay/busybox`,
pushes it, removes it and pulls it back with the runtime's own `docker`. A doctor line that reports
the relay skipped or failed fails the check. On Podman machine it pushes and pulls with
`podman push --tls-verify=false` instead, as Podman sends `localhost` registries HTTPS. Docker
Desktop with host networking turned on may forward the port like OrbStack and Colima do; run the
check once with it on when that's at hand.

### Containerized Instance registry (macOS and Windows)

A Containerized Instance needs no Registry relay: the runtime binds its Published registry port
inside its VM too, where the runtime's own `docker push` reaches it (#835). Check 9 proves it on
each runtime. On macOS it runs the release's image as an Ephemeral Containerized Instance with IAM
and Artifact Registry and `-p 127.0.0.1:4561:4561`; on Windows the container of checks 1–4 already
publishes 4561. In the container, `groundfog doctor` must report the Registry relay off because of the
Published registry port, and `$GROUNDFOG_REGISTRY` must be `127.0.0.1:4561`. Then, like check 8, it
creates a Docker repository with `gcloud` and pushes and pulls
`$GROUNDFOG_REGISTRY/us-central1-docker.pkg.dev/prerelease/published/busybox` with the runtime's own
`docker` (`podman --tls-verify=false` on Podman machine). When it fails on a Required runtime, open
an issue for that runtime.

### What stays manual

Installing the runtimes, and committing the README's runtime table.

## Security advisories

A fix for a draft security advisory is made in the advisory's temporary private fork, never on
`origin`. A pushed branch, issue or pull request would disclose a working exploit before a release
fixes it. CI doesn't run on those forks, so the steps below stand in for it:

1. Fix each advisory in its own fork's pull request, with commits signed off as the `dco` job
   requires. Leave ADR numbers for the fixes unused on `main` until they merge.
2. Merge every fix branch going into the release onto current `main` in a local worktree. Check
   that they merge cleanly, then run `go build ./...`, `go vet ./...` and `just test` there. CI
   would also run the changed packages' tests on macOS and Windows, so run `go test` for those
   packages on both hosts too.
3. Run the Pre-release host checks on macOS and Windows from that same merge, before anything
   reaches `main`. Once the fixes merge, they are public until the release ships, so only the
   tag should be left to do.
4. Click "Merge pull request(s)" on each advisory's page. The advisory page can't show `ci-ok`
   for a fork's pull request, so an admin bypasses it. Record the bypass in the release PR.
5. Wait for `main`'s CI to pass. A failure is fixed in a public pull request, since the fixes
   are public by then.
6. Commit `docs/releases/vX.Y.Z.md` with a Security section that links each advisory, then tag.
7. Once the release is published, publish each advisory, then close the code scanning alerts
   that the fixes resolve.
