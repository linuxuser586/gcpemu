---
title: Projects and IAM
description: How Projects come into being in an Instance, which Principal a request is attributed to, and the IAM enforcement levels.
sidebar:
  order: 2
---

## Projects

A **Project** exists in an Instance once a request a Service handles names it: there is nothing
to create first. With `--strict-projects` a Project must be declared first, as in a
[Seed file](/guides/running/seed-files/), and requests for others are refused. Choosing a Project in the Web console only
scopes what it shows.

## Principals

The **Principal** is the identity a request is attributed to for IAM checks: a user, a service
account, or a workload's federated identity.

**Credentials** are any non-empty `Authorization` header, whatever its scheme, or a request
signature in the query string, such as a signed URL. Credentials that resolve to no Principal have
failed.

The **Default principal** is assumed for a request that carries no credentials; the token `owner`
counts as none. That is why `gcloud` with `CLOUDSDK_AUTH_ACCESS_TOKEN_FILE` holding `owner`, and
`groundfog tofu-provider`'s `access_token = "owner"`, work with no setup. A caller from another
machine on the LAN never gets the Default principal.

## IAM enforcement level

Whether an Instance checks IAM:

| Level | Effect |
| --- | --- |
| `off` | IAM is not checked |
| `audit` (default) | a denial is logged, and the call is allowed |
| `enforce` | a denial is refused, as on GCP |

`--iam-mode` sets it at start, and the Admin API switches it while the Instance runs. Under
`enforce`, failed credentials are refused; under `audit` and `off` they are the Default
principal's. [Configuration](/reference/configuration/#iam-enforcement) has the details, and the
[IAM emulator](/guides/products/iam/) page what IAM covers.

## Delegated Projects and APIs

An Instance can hand whole Projects to a **Linked Instance**, usually on another machine, after
both sides approve a **Pairing**. The front Instance authenticates each caller and asserts their
Principal, and the Linked Instance checks IAM itself
([Linked Instances](/guides/networking/linked-instances/)).

An API with no Service, such as Firestore's, can be a **Delegated API**, forwarded to an
[External emulator](/guides/running/external-emulators/). The Instance checks no IAM for it and
claims no Fidelity for it.
