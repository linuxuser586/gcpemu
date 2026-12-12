---
title: Pub/Sub emulator
description: groundfog emulates Pub/Sub over gRPC and REST, with streaming pull, ordering, dead-letter topics, filters, push with OIDC, exactly-once delivery, snapshots and schemas.
---

groundfog's `pubsub` Service emulates Pub/Sub over gRPC and REST. Clients find it at
`PUBSUB_EMULATOR_HOST` (port 8085 by default), which `groundfog env` sets, and through the API
gateway at `/pubsub/v1/`. It runs beside the other Services, so a Cloud Storage notification or
a Cloud Build trigger uses the same topics, and IAM applies to it as to them.

## What works

- gRPC and REST, streaming pull, ordering keys, dead-letter topics, filters
- Push subscriptions with OIDC tokens, exactly-once delivery
- Snapshots and seek, schemas
- Cloud Monitoring's subscription metrics (`num_undelivered_messages`,
  `oldest_unacked_message_age`, `dead_letter_message_count`) through `timeSeries.list`

| Fidelity | Behaviour |
| --- | --- |
| Faithful | Delivery, ordering, DLQ, filters, push, exactly-once |
| Recorded | Message storage policy, CMEK |

[Fidelity](/concepts/fidelity/) explains the levels.

## Clients

Go, Python, Node and Java clients honour `PUBSUB_EMULATOR_HOST`. Node Pub/Sub before google-gax
6.18.0 and Java Pub/Sub on the plaintext channel need a universe setting with an emulator key:
[gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/#emulator-keys).

Next: [test Pub/Sub and Cloud Storage code](/guides/jobs/test-pubsub-and-cloud-storage/).
