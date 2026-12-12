---
title: Fidelity
description: The four Fidelity levels groundfog states for each emulated behaviour, and how the Conformance suite holds Faithful behaviour to GCP.
sidebar:
  order: 5
---

groundfog is real where behaviour is the point (Kubernetes, PostgreSQL, HTTP, DNS, OCI) and
simulated where GCP's behaviour is infrastructure you never see. **Fidelity** says how closely one
behaviour matches GCP, as one of four levels:

| Level | Meaning |
| --- | --- |
| **Real** | The actual software runs, such as Postgres for Cloud SQL or k3s for GKE; behaviour is exact for your purposes |
| **Faithful** | Reimplemented to match GCP's documented and observed behaviour, and checked against GCP by the Conformance suite |
| **Recorded** | Accepted, stored and returned by the API, with no effect, such as a machine type or a maintenance window |
| **Absent** | Answers `UNIMPLEMENTED` (gRPC) or HTTP 501, naming the field or method |

The [coverage matrix](/reference/coverage/) lists each Product's behaviours by level, and each
Product's page says where it differs from GCP.

## How Faithful is checked

The Conformance suite runs one test body against both GCP and an Instance. Against GCP it writes
a **Recording** of every exchange; against an Instance it compares each response with the
Recording, and any difference is a **Mismatch** that fails the test
([Acceptance suites](/project/acceptance-suites/#conformance-suite-srs-111-adr-0023)).

## Delegated APIs

An API forwarded to an [External emulator](/guides/running/external-emulators/) has no Fidelity:
groundfog claims nothing for it, and its behaviour is the emulator's.
