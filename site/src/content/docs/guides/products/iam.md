---
title: IAM emulator
description: groundfog emulates IAM service accounts and keys, roles, policies with conditions, deny policies, the token endpoint, IAM Credentials, the metadata server and STS.
---

groundfog's `iam` Service emulates IAM, and every other Service checks its policies. The IAM
enforcement level decides what a denial does: `audit` (the default) logs it and allows the call,
`enforce` refuses it, `off` skips the check ([Projects and IAM](/concepts/projects-and-iam/)).

## What works

- Service accounts and keys, predefined and custom roles, policies with conditions
- IAM v2 deny policies on projects, checked before any allow policy
- The OAuth2 token endpoint, IAM Credentials (`generateAccessToken`, `signBlob`, …)
- The metadata server, at `GCE_METADATA_HOST` (port 8988 by default), and Workload Identity in GKE
  pods
- STS and Workload Identity Federation: OIDC token exchange; AWS and SAML providers are managed only
- Service Usage: the enabled APIs per project

| Fidelity | Behaviour |
| --- | --- |
| Faithful | Policies, roles, tokens, impersonation, metadata server |
| Recorded | Org policy, recommender, audit logs as a separate API |

[Fidelity](/concepts/fidelity/) explains the levels.

## Enforcing IAM

`--iam-mode enforce` (or `PUT /_emu/v1/iam/enforcement` while the Instance runs) refuses calls the
caller has no permission for. The Web console's IAM audit view lists every denial with the
smallest predefined role that grants it ([Web console](/guides/running/web-console/)). Deny
policies and failed credentials: [Configuration](/reference/configuration/#iam-enforcement).
