---
title: Secret Manager emulator
description: groundfog emulates Secret Manager over gRPC and REST, with global and regional secrets, versions, aliases, IAM, expiry, event notifications and Cloud SQL password rotation.
---

groundfog's `secrets` Service emulates Secret Manager over gRPC and REST, at the global and
regional endpoints, through the API gateway.

## What works

- Global and regional secrets, versions and aliases, IAM
- Expiry and delayed destruction on the [emulator clock](/get-started/first-run/#the-emulator-clock)
- Pub/Sub event notifications
- Managed rotation of Cloud SQL passwords

| Fidelity | Behaviour |
| --- | --- |
| Faithful | Secrets, versions, aliases, expiry, delayed destruction, event notifications, managed rotation of Cloud SQL credentials |
| Recorded | Replication policy, CMEK, the secret's own identity (`policy_member`) |

[Fidelity](/concepts/fidelity/) explains the levels. GKE clusters can mount secrets through the
Secret Manager add-on ([GKE](/guides/products/gke/)), and Cloud Build reads them through
`availableSecrets.secretManager` ([Cloud Build](/guides/products/cloud-build/)).
