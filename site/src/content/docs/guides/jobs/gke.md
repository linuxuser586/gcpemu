---
title: Run a GKE cluster locally
description: Create a GKE cluster backed by real k3s nodes with gcloud or OpenTofu, and use it with kubectl and Helm as you would on GCP.
sidebar:
  order: 3
---

GKE clusters run as real k3s clusters in containers, so the host needs a
[container runtime](/guides/running/container-runtime/), with enough memory for the nodes
([GKE sizing](/guides/kubernetes/gke-sizing/)). `kubectl` reaches a cluster through
`gke-gcloud-auth-plugin`, as on GCP.

```sh
groundfog start --detach --services gke
eval "$(groundfog env)"
echo owner > /tmp/tok; export CLOUDSDK_AUTH_ACCESS_TOKEN_FILE=/tmp/tok
export CLOUDSDK_CORE_PROJECT=my-project

gcloud container clusters create demo --zone=us-central1-a --num-nodes=1
gcloud container clusters get-credentials demo --zone=us-central1-a
kubectl get nodes
helm upgrade --install my-app ./chart --wait

gcloud container clusters delete demo --zone=us-central1-a
groundfog stop
```

The `gke` Service brings the Services it depends on with it. `groundfog wait --for` can wait for a
cluster to be running ([Wait for resources](/guides/running/wait-for-resources/)), and an OpenTofu
`google_container_cluster` works the same way ([Apply OpenTofu modules](/guides/jobs/opentofu/)).

## Next

- [GKE emulator](/guides/products/gke/): what is emulated, node pools, Workload Identity,
  Ingress and Gateway API, Autopilot.
- [Kubernetes Services from the host](/guides/kubernetes/services-from-the-host/) and the
  [cluster DNS endpoint](/guides/kubernetes/cluster-dns-endpoint/).
- [Real hostnames](/guides/networking/real-hostnames/): pods call Google APIs with no Endpoint
  override.
