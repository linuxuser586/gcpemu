<!-- PROTOTYPE (throwaway, branch prototype/readme-shape): README variant B for "User-first README shape" (#1301). Not for merging. -->

> **Prototype switcher:** [← A](A-landing-page.md) · **B — Task-first recipes** · [C →](C-thin-pointer.md) · [index](README.md)

---

# groundfog

A local emulator for Google Cloud (GCP): run Cloud Storage, Pub/Sub, Cloud SQL, GKE and more on your machine, and point gcloud, OpenTofu, client SDKs and kubectl at it.

[Docs](https://groundfog.dev) · [Install](#install) · [Products](https://groundfog.dev/coverage) · [Discussions](https://github.com/groundfog-dev/groundfog/discussions) · [Contributing](CONTRIBUTING.md)

## What do you want to do?

- [Test code that uses Pub/Sub or Cloud Storage, without a GCP project](#test-pubsub-and-cloud-storage-code)
- [Run `tofu apply` against a local GCP](#run-opentofu-against-a-local-gcp)
- [Deploy to a GKE cluster on your laptop](#deploy-to-a-local-gke-cluster)
- [Use a real Cloud SQL (PostgreSQL) database in tests](#use-cloud-sql-in-tests)
- [Run it in GitHub Actions](#run-it-in-github-actions)

### Install

```sh
curl -fsSLo groundfog https://github.com/groundfog-dev/groundfog/releases/latest/download/groundfog-linux-amd64 && chmod +x groundfog
# or: docker run -d -p 4562:4562 -p 4443:4443 -p 8085:8085 ghcr.io/groundfog-dev/groundfog:0
```

Binaries for Linux, macOS and Windows on amd64 and arm64. [Verify the signature →](https://groundfog.dev/verify)

### Test Pub/Sub and Cloud Storage code

```sh
groundfog start --detach --services gcs,pubsub
eval "$(groundfog env)"      # sets PUBSUB_EMULATOR_HOST, STORAGE_EMULATOR_HOST, …
go test ./...                # or pytest, npm test: client libraries pick the variables up
```

[Pub/Sub guide →](https://groundfog.dev/pubsub) · [Cloud Storage guide →](https://groundfog.dev/gcs)

### Run OpenTofu against a local GCP

```sh
groundfog start --detach
groundfog tofu-provider --project my-project > provider.tf   # provider "google" with Endpoint overrides
tofu init && tofu apply
```

[OpenTofu guide →](https://groundfog.dev/tofu)

### Deploy to a local GKE cluster

```sh
gcloud container clusters create demo --zone us-central1-a
gcloud container clusters get-credentials demo --zone us-central1-a
kubectl apply -f deployment.yaml
```

Real k3s underneath: node pools, Workload Identity, Ingress and Gateway API load balancers. [GKE guide →](https://groundfog.dev/gke)

### Use Cloud SQL in tests

```sh
gcloud sql instances create db --database-version POSTGRES_17 --tier db-custom-1-3840
# connect through the Cloud SQL connector on :3307, or with IAM database auth
```

[Cloud SQL guide →](https://groundfog.dev/sql)

### Run it in GitHub Actions

```yaml
- uses: groundfog-dev/setup-groundfog@v0
  with:
    services: gcs,pubsub,sql
    seed: test/seed.yaml
```

On failure it uploads logs, the request log and a resource dump. [Action docs →](https://github.com/groundfog-dev/setup-groundfog)

## How is this different from…

- **A real GCP project?** Free, offline, seconds to create GKE and Cloud SQL, and resettable with snapshots.
- **Google's `gcloud beta emulators`?** Those are one Product per process with no IAM. groundfog runs 14 Products in one binary that share IAM, networking and DNS.

---

<sub>Not affiliated with or endorsed by Google LLC. Google Cloud, GCP, GKE, BigQuery and related marks are trademarks of Google LLC. Kubernetes is a registered trademark of The Linux Foundation.</sub>
