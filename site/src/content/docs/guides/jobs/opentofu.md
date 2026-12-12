---
title: Apply OpenTofu modules locally
description: Point OpenTofu's google provider at a groundfog Instance with groundfog tofu-provider, and apply, plan and destroy your modules unmodified.
sidebar:
  order: 2
---

`groundfog tofu-provider` prints a `provider "google"` block with an Endpoint override for every
Service the running Instance serves, so start the Instance with the Services your modules use
first:

```sh
groundfog start --detach --services iam,gcs,pubsub,dns,compute
groundfog tofu-provider --project my-project > provider_override.tf
tofu init
tofu apply
tofu plan        # expect no changes
tofu destroy
groundfog stop
```

The block sets `project`, `region` (`--region`, default `us-central1`), `access_token = "owner"`,
which the emulator accepts as the Default principal, and one `*_custom_endpoint` per API.
A file whose name ends in `_override.tf` merges into the module's own `provider "google"` block, so
the module itself stays as it is for GCP.

## `google-beta`

`groundfog tofu-provider --beta` also prints a `provider "google-beta"` block for modules that use
`provider = google-beta`. It has the same Endpoint overrides, except that container's is
`/container/v1beta1/`. It is opt-in because a `google-beta` block makes OpenTofu require the
`hashicorp/google-beta` provider.

## Why `universe_domain`

Both blocks set `universe_domain = "groundfog.invalid"`. Without it, the provider looks up the
caller's email at `openidconnect.googleapis.com` every time it is configured. No Endpoint
override covers that URL, so each run calls Google, or stalls for about 10 minutes when there is no DNS.
An API that the block gives no Endpoint override is addressed as `<api>.groundfog.invalid`, which never
resolves, so the call fails instead of reaching Google. Providers older than 7.2 still make the
lookup. Upgrade them, or set `HTTPS_PROXY` to an address that refuses connections.

A provider block that loads a service-account key the emulator issued needs the same setting
([gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/)).

## What is covered

Cloud SQL, GKE and Cloud Build resources need a
[container runtime](/guides/running/container-runtime/). The
[OpenTofu acceptance](/project/acceptance-suites/#opentofu-acceptance-srs-111-if-001) applies one
module per service area with the current and previous minors of `google` and `google-beta`; the
resource types its modules declare are the supported surface. The
[coverage matrix](/reference/coverage/) lists the Products.
