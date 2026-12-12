---
title: Point clients at an Instance
description: groundfog env prints the variables that send gcloud, OpenTofu, the client libraries and kubectl to a running Instance.
sidebar:
  order: 3
---

`groundfog env` prints the environment variables that point clients at a running Instance: the
`*_EMULATOR_HOST` variables (`STORAGE_EMULATOR_HOST`, `PUBSUB_EMULATOR_HOST`, …), gcloud's
`CLOUDSDK_API_ENDPOINT_OVERRIDES_*`, `GCE_METADATA_HOST` for the metadata server, `KUBECONFIG` for
GKE clusters, the Instance's own `GROUNDFOG_*` endpoints (`GROUNDFOG_GATEWAY`, `GROUNDFOG_REGISTRY`,
`GROUNDFOG_CA_FILE`, each load balancer's `GROUNDFOG_LB_*`, …) and the universe settings that keep a
client from reaching Google by mistake.

```sh
eval "$(groundfog env)"
```

`--shell` picks the syntax: `bash` (the default), `fish`, `powershell` (or `pwsh`), or `github`
for `$GITHUB_ENV`. From PowerShell:

```powershell
groundfog env --shell powershell | Out-String | Invoke-Expression
```

Windows PowerShell 5.1 reads a program's output in the console's OEM code page, so if a path
such as your profile folder has non-ASCII characters, run
`[Console]::OutputEncoding = [Text.Encoding]::UTF8` first. PowerShell 7 already reads UTF-8.

## Options

- `--trust` also sets `SSL_CERT_FILE` to `<data-dir>/ca-bundle.pem`, the host's Public roots plus
  the Instance CA, so HTTPS clients in that shell trust the Instance without installing its CA
  ([Real hostnames](/guides/networking/real-hostnames/)).
- `--no-universe` leaves out `CLOUDSDK_CORE_UNIVERSE_DOMAIN`, for a shell that also points gcloud at
  Google with stored credentials
  ([gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/)).

## What the variables mean

- `KUBECONFIG` always names the Admin kubeconfig in the data directory, whether or not a cluster
  runs, so its being set doesn't mean a cluster exists (ADR 0086). `kubectl config get-contexts -o
  name` prints one context per running cluster.
- Each load balancer forwarding rule's host listener is `GROUNDFOG_LB_<PROJECT>_<REGION|GLOBAL>_<NAME>`,
  and `GROUNDFOG_LB_<NAME>` while the name is unique; each GKE `LoadBalancer` Service the host reaches
  through the emulator is `GROUNDFOG_GKE_<CLUSTER>_<NAMESPACE>_<SERVICE>_<PORT>`
  ([Service endpoints](/reference/service-endpoints/)).
- `CLOUDSDK_CORE_UNIVERSE_DOMAIN` and `GOOGLE_CLOUD_UNIVERSE_DOMAIN` are `groundfog.invalid`, so an
  API with no endpoint override fails instead of reaching Google
  ([Escaped requests](/concepts/endpoints-and-escaped-requests/)).

`groundfog run` adds the same variables to the environment of the command it runs
([Run one command](/guides/running/run-one-command/)).
