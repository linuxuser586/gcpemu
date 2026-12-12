---
title: Artifact Registry emulator
description: groundfog emulates Artifact Registry's API and runs an OCI registry, with pull-through cache, remote and virtual repositories.
---

groundfog's `ar` Service emulates the Artifact Registry API and serves an OCI Distribution v1.1
registry (port 4561 by default, `$GROUNDFOG_REGISTRY`). Images are named as on GCP behind the
registry's address: `127.0.0.1:4561/LOCATION-docker.pkg.dev/PROJECT/REPO/IMAGE`, or
`LOCATION-docker.pkg.dev/...` itself in [Host mode](/guides/networking/real-hostnames/#host-mode).

## What works

- The repositories API, with Operations
- An OCI Distribution v1.1 registry with referrers
- Pull-through cache, remote and virtual repositories

| Fidelity | Behaviour |
| --- | --- |
| Real | OCI registry |
| Faithful | AR API, auth |
| Recorded | Vulnerability scanning, CMEK |

[Fidelity](/concepts/fidelity/) explains the levels.

## Pushing and pulling

`docker`, `crane`, `oras`, `helm` and `trivy` work against `$GROUNDFOG_REGISTRY` without logging in
([gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/#registry-clients)).
On a VM runtime such as Docker Desktop, the Registry relay lets the runtime's own `docker push`
reach it ([Container runtime](/guides/running/container-runtime/#pushing-images-on-a-vm-runtime)).
GKE nodes pull every image through it ([Real hostnames](/guides/networking/real-hostnames/#gke-pods)).
