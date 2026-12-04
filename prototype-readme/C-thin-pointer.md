<!-- PROTOTYPE (throwaway, branch prototype/readme-shape): README variant C for "User-first README shape" (#1301). Not for merging. -->

> **Prototype switcher:** [← B](B-task-first.md) · **C — Thin pointer to the docs site** · [A →](A-landing-page.md) · [index](README.md)

---

# groundfog

**A local emulator for Google Cloud (GCP).** Run Cloud Storage, Pub/Sub, Cloud SQL, GKE and more on your machine, and point gcloud, OpenTofu, client SDKs and kubectl at it.

```sh
docker run -d -p 4562:4562 -p 4443:4443 -p 8085:8085 ghcr.io/groundfog-dev/groundfog:0
```

**Products:** Cloud Storage · Pub/Sub · Cloud SQL · GKE · IAM · Secret Manager · Cloud Build · Artifact Registry · Cloud DNS · VPC · Cloud NAT · Load Balancing · Cloud CDN · Certificate Manager

## 📖 Everything else is at [groundfog.dev](https://groundfog.dev)

| | |
| --- | --- |
| [Getting started](https://groundfog.dev/start) | Install the binary, Docker image or GitHub Action |
| [Guides](https://groundfog.dev/guides) | Per-Product how-tos, OpenTofu, client SDKs, CI |
| [Reference](https://groundfog.dev/reference) | CLI, configuration, admin API, coverage matrix |
| [Verify a release](https://groundfog.dev/verify) | cosign, SBOM, SLSA provenance |

[Discussions](https://github.com/groundfog-dev/groundfog/discussions) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · Apache-2.0

---

<sub>Not affiliated with or endorsed by Google LLC. Google Cloud, GCP, GKE, BigQuery and related marks are trademarks of Google LLC. Kubernetes is a registered trademark of The Linux Foundation.</sub>
