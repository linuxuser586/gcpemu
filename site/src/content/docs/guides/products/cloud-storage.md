---
title: Cloud Storage emulator
description: groundfog emulates Cloud Storage's JSON and XML APIs on local disk, with resumable uploads, generations, signed URLs, notifications and IAM.
---

groundfog's `gcs` Service emulates Cloud Storage: the JSON and XML APIs, with objects stored on
local disk. Clients find it at `STORAGE_EMULATOR_HOST` (port 4443 by default), which
`groundfog env` sets, and through the API gateway at `/storage/v1/`.

## What works

- JSON and XML APIs, resumable uploads, generations and preconditions, checksums
- V4 signed URLs, and HMAC keys
- Pub/Sub notifications, lifecycle rules (on the [emulator clock](/get-started/first-run/#the-emulator-clock))
- Legacy ACLs, and managed folders with IAM

| Fidelity | Behaviour |
| --- | --- |
| Real | Byte storage |
| Faithful | JSON/XML API, generations, preconditions, signed URLs, notifications, managed folder IAM |
| Recorded | Storage classes, location/dual-region, Autoclass, CMEK, legacy ACLs (IAM alone grants access) |

[Fidelity](/concepts/fidelity/) explains the levels.

## Clients

The Go client library reads `STORAGE_EMULATOR_HOST` as it is. The Python, Node and Java clients
need the scheme or the host set by hand:
[gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/#client-libraries).
`gcloud storage sign-url` needs `--path-style-url` and an emulator key.

Next: [test Pub/Sub and Cloud Storage code](/guides/jobs/test-pubsub-and-cloud-storage/).
