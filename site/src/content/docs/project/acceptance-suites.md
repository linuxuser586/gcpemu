---
title: Acceptance suites
description: The Reference stack, Autopilot acceptance, client compatibility, the Conformance suite, Kubernetes conformance and the OpenTofu acceptance, and how to run each.
sidebar:
  order: 3
---

These suites accept the emulator as a whole against the SRS (section 11), beyond the unit tests
`just test` runs. Each needs more than Go: a container runtime, `tofu`, gcloud or internet access,
as it says. The [contributing guide](/project/contributing/) covers the everyday recipes.

## Reference stack (SRS 11.2)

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

## Autopilot acceptance (SRS 11.4)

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

## Client compatibility (SRS 7.1)

`just compat` runs the real clients against a detached instance with only Endpoint
overrides: `gcloud` (storage, pubsub, secrets, iam, dns, compute load balancing and NAT, artifacts,
sql, container), `kubectl` through `gke-gcloud-auth-plugin`, Helm, Docker, `crane`, `ko`, `psql`,
the Cloud SQL Auth Proxy v2 (including automatic IAM authentication) and `dig`. gcloud (with the
`gke-gcloud-auth-plugin` component), kubectl, dig and Docker come from `PATH`; Helm, crane, ko
and the Auth Proxy are downloaded at pinned, checksum-verified versions.

gcloud runs behind the same Escape guard as the [OpenTofu acceptance](#opentofu-acceptance-srs-111-if-001), with `NO_PROXY`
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

## Conformance suite (SRS 11.1, ADR 0023)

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

## Kubernetes conformance (SRS 11.1)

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
conformance images from the internet. Sonobuoy runs behind the [Escape guard](#opentofu-acceptance-srs-111-if-001), with
`NO_PROXY` covering loopback and the cluster's Public endpoint, so any other host it reaches fails the
test, named. The `escape-guard` subtest points Sonobuoy at `kube-conformance.groundfog.invalid` and
fails unless the guard refuses it. `just compat` skips it.

## OpenTofu acceptance (SRS 11.1, IF-001)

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
