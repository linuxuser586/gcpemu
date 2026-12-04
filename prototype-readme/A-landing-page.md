<!-- PROTOTYPE (throwaway, branch prototype/readme-shape): README variant A for "User-first README shape" (#1301). Not for merging. -->

> **Prototype switcher:** [← C](C-thin-pointer.md) · **A — Landing page** · [B →](B-task-first.md) · [index](README.md)

---

<p align="center"><img src="https://placehold.co/120x120?text=logo" alt="groundfog logo placeholder" width="120"></p>

<h1 align="center">groundfog</h1>

<p align="center"><b>A local emulator for Google Cloud (GCP): run Cloud Storage, Pub/Sub, Cloud SQL, GKE and more on your machine, and point gcloud, OpenTofu, client SDKs and kubectl at it.</b></p>

<p align="center">
  <a href="#"><img src="https://img.shields.io/github/v/release/groundfog-dev/groundfog" alt="release"></a>
  <a href="#"><img src="https://img.shields.io/github/actions/workflow/status/groundfog-dev/groundfog/ci.yml?branch=main" alt="CI"></a>
  <a href="#"><img src="https://img.shields.io/badge/OpenSSF_Scorecard-placeholder-lightgrey" alt="OpenSSF Scorecard"></a>
  <a href="#"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="license"></a>
  <a href="https://groundfog.dev"><img src="https://img.shields.io/badge/docs-groundfog.dev-informational" alt="docs"></a>
</p>

<!-- screenshot / asciinema placeholder: `groundfog start` → `tofu apply` → the Web console showing the created resources -->

## Why groundfog?

|  | A real GCP project | Google's emulators (`gcloud beta emulators …`) | **groundfog** |
| --- | --- | --- | --- |
| Cost and quotas | Billed, quota-limited | Free | Free |
| Products | All | One per process (Pub/Sub, Firestore, Bigtable, Spanner, Datastore) | 14 in one binary, wired together |
| IAM | Real | None | Service accounts, policies, conditions; audit or enforce |
| OpenTofu / Terraform | Yes | No | Yes: `groundfog tofu-provider` writes the provider block |
| GKE, Cloud SQL, load balancers | Minutes to create | No | Real k3s clusters and PostgreSQL containers, seconds |
| Offline, in CI | No | Yes | Yes, with a GitHub Action |

## Quick start

**Binary** (Linux, macOS, Windows; amd64 and arm64):

```sh
curl -fsSLo groundfog https://github.com/groundfog-dev/groundfog/releases/latest/download/groundfog-linux-amd64
chmod +x groundfog
./groundfog start --detach --services gcs,pubsub
eval "$(./groundfog env)"          # STORAGE_EMULATOR_HOST, PUBSUB_EMULATOR_HOST, …
gcloud storage buckets create gs://demo --project my-project
```

**Docker:**

```sh
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 ghcr.io/groundfog-dev/groundfog:0
```

**GitHub Actions:**

```yaml
- uses: groundfog-dev/setup-groundfog@v0
  with:
    services: gcs,pubsub,sql
```

Next: [Getting started](https://groundfog.dev/start) · [Use it with OpenTofu](https://groundfog.dev/tofu) · [Use it in tests](https://groundfog.dev/tests)

## Supported Products

| Product | Highlights | Guide |
| --- | --- | --- |
| Cloud Storage | JSON + XML APIs, resumable uploads, V4 signed URLs, notifications, lifecycle | [→](https://groundfog.dev/gcs) |
| Pub/Sub | gRPC + REST, streaming pull, ordering, DLQ, push with OIDC, exactly-once | [→](https://groundfog.dev/pubsub) |
| Cloud SQL | Real PostgreSQL 14–18, connector, IAM DB auth, backups, PITR | [→](https://groundfog.dev/sql) |
| GKE | Real k3s clusters, node pools, Workload Identity, Ingress and Gateway API | [→](https://groundfog.dev/gke) |
| IAM | Service accounts and keys, policies with conditions, deny policies, WIF | [→](https://groundfog.dev/iam) |
| Secret Manager | Versions, aliases, expiry, rotation | [→](https://groundfog.dev/secrets) |
| Cloud Build | Steps as containers, triggers, substitutions, secrets | [→](https://groundfog.dev/build) |
| Artifact Registry | OCI registry, remote and virtual repositories | [→](https://groundfog.dev/ar) |
| Cloud DNS · VPC · Cloud NAT | Zones, networks, firewalls, NAT egress | [→](https://groundfog.dev/networking) |
| Load Balancing · Cloud CDN · Certificate Manager | L7 proxy with mTLS, caching, managed certs from a local CA | [→](https://groundfog.dev/lb) |

[Full coverage matrix →](https://groundfog.dev/coverage)

## Learn more

- [Documentation](https://groundfog.dev): guides, reference, configuration
- [Verify a release](https://groundfog.dev/verify): cosign signatures, SBOMs, SLSA provenance
- [Discussions](https://github.com/groundfog-dev/groundfog/discussions): questions and ideas
- [Contributing](CONTRIBUTING.md) · [Governance](GOVERNANCE.md) · [Security](SECURITY.md)

---

<sub>Not affiliated with or endorsed by Google LLC. Google Cloud, GCP, GKE, BigQuery and related marks are trademarks of Google LLC. Kubernetes is a registered trademark of The Linux Foundation.</sub>
