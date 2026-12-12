# groundfog

A single Go binary that emulates a subset of Google Cloud's Products on a workstation or in CI, so the
same OpenTofu modules, client SDKs and application code that target GCP run unmodified
except for Endpoint overrides. See [the SRS](docs/srs.md).

**Documentation: [groundfog.dev](https://groundfog.dev)**

## Status

Milestones **M1** (core, IAM, Cloud Storage, Pub/Sub, Cloud DNS, Artifact Registry),
**M2** (compute networking, Cloud SQL, GKE, Cloud NAT) and **M3** (Application Load Balancer,
Cloud CDN, backend mTLS, Certificate Manager, Host mode) are implemented, and so is Cloud Build.
The full SRS 11.2 Reference stack (steps 1–10) passes on linux/amd64 (`just e2e`). The
[coverage matrix](https://groundfog.dev/reference/coverage/) lists every Product, its Fidelity and
the APIs delegated to other emulators.

## Quick start

```sh
groundfog start --detach --services gcs,pubsub --seed seed.yaml
eval "$(groundfog env)"       # STORAGE_EMULATOR_HOST, PUBSUB_EMULATOR_HOST, GCE_METADATA_HOST, …
groundfog status
groundfog stop
```

[Install](https://groundfog.dev/get-started/install/) covers the release binary, the container
image and the GitHub Action; [First run](https://groundfog.dev/get-started/first-run/) goes on
from here.

## Documentation

- **Get started:** [install](https://groundfog.dev/get-started/install/),
  [first run](https://groundfog.dev/get-started/first-run/),
  [point clients at an Instance](https://groundfog.dev/get-started/env/),
  [verify a release](https://groundfog.dev/get-started/verify-a-release/)
- **Jobs:** [test Pub/Sub and Cloud Storage code](https://groundfog.dev/guides/jobs/test-pubsub-and-cloud-storage/)
  (including Go tests with `emutest`), [OpenTofu](https://groundfog.dev/guides/jobs/opentofu/),
  [GKE](https://groundfog.dev/guides/jobs/gke/), [Cloud SQL](https://groundfog.dev/guides/jobs/cloud-sql/),
  [GitHub Actions](https://groundfog.dev/guides/jobs/github-actions/)
- **Products:** one page per emulated Product, from
  [Cloud Storage](https://groundfog.dev/guides/products/cloud-storage/) to
  [Cloud Build](https://groundfog.dev/guides/products/cloud-build/), and
  [BigQuery](https://groundfog.dev/guides/products/bigquery/) (partial, delegated)
- **Running groundfog:** [one command](https://groundfog.dev/guides/running/run-one-command/),
  [waiting for resources](https://groundfog.dev/guides/running/wait-for-resources/),
  [State snapshots](https://groundfog.dev/guides/running/state-snapshots/),
  [Seed files](https://groundfog.dev/guides/running/seed-files/),
  [Deterministic Instances](https://groundfog.dev/guides/running/deterministic-instances/),
  [Windows](https://groundfog.dev/guides/running/windows/),
  [the Web console](https://groundfog.dev/guides/running/web-console/),
  [External emulators](https://groundfog.dev/guides/running/external-emulators/),
  [container runtimes](https://groundfog.dev/guides/running/container-runtime/),
  [the container image](https://groundfog.dev/guides/running/container-image/)
- **Networking:** [serving the LAN](https://groundfog.dev/guides/networking/lan/),
  [Linked Instances](https://groundfog.dev/guides/networking/linked-instances/),
  [real hostnames and Host mode](https://groundfog.dev/guides/networking/real-hostnames/),
  [gcloud and the client libraries](https://groundfog.dev/guides/networking/gcloud-and-client-libraries/),
  [VPC workloads reaching the host](https://groundfog.dev/guides/networking/vpc-workloads-reaching-the-host/)
- **Kubernetes:** [GKE sizing](https://groundfog.dev/guides/kubernetes/gke-sizing/),
  [Services from the host](https://groundfog.dev/guides/kubernetes/services-from-the-host/),
  [the cluster DNS endpoint](https://groundfog.dev/guides/kubernetes/cluster-dns-endpoint/)
- **Reference:** [coverage](https://groundfog.dev/reference/coverage/),
  [CLI](https://groundfog.dev/reference/cli/),
  [configuration and `GROUNDFOG_*` variables](https://groundfog.dev/reference/configuration/),
  [Admin API](https://groundfog.dev/reference/admin-api/),
  [Service endpoints](https://groundfog.dev/reference/service-endpoints/)
- **Project:** [releases](https://groundfog.dev/releases/),
  [acceptance suites](https://groundfog.dev/project/acceptance-suites/),
  [requirements and design records](https://groundfog.dev/project/design-records/)

The site's source is in [`site/`](site/); its pages are Markdown in `site/src/content/docs/`.

## Development

[CONTRIBUTING.md](CONTRIBUTING.md) covers setup, the `just` recipes, tests, the docs site and pull
requests. [CONTEXT.md](CONTEXT.md) is the glossary, [docs/adr/](docs/adr/) holds the design
decisions, and [SECURITY.md](SECURITY.md) says how to report a vulnerability.

## Licence and trademarks

Licensed under Apache-2.0.

Not affiliated with or endorsed by Google LLC. Google Cloud, GCP, GKE, BigQuery and related marks
are trademarks of Google LLC. Kubernetes is a registered trademark of The Linux Foundation.
