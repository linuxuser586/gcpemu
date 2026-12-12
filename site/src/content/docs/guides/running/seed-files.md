---
title: Seed files
description: Declare the Projects, resources and Fault rules an Instance starts with.
sidebar:
  order: 4
---

A seed file declares the Projects, resources and Fault rules an Instance should contain. `groundfog
start --seed FILE` applies it before the Instance reports ready, and Seeding is idempotent.
`groundfog export` prints a running Instance's resources as a seed file.

Top-level keys are `projects`, `faults` and Service IDs (`iam`, `compute`, `gcs`, `pubsub`,
`dns`, `ar`, `sql`, `gke`, …). Each Service documents its section in its `seed.go`, such as
[`services/gcs/seed.go`](https://github.com/groundfog-dev/groundfog/blob/main/services/gcs/seed.go).

A seed file is treated as untrusted, since it may come from a repository someone else wrote. Every
file it names (GCS `path`, `*File`, `dataFile`, `definitionFile`, `initSQL.file`, `keyFile`) must lie
inside the seed file's own directory: absolute paths, `..` that leaves it and symlinks that lead out
are refused (ADR 0102). A seed uploaded as a body (`POST /_emu/v1/seed`, the Web console) has no
directory, so it may name no files; start with `--seed FILE` or `POST /_emu/v1/seed?path=FILE`
instead.

An exported seed file holds Projects, each Service's resources and the Fault rules, with GCS object
content inline; server-assigned fields and data plane contents (Postgres rows, Kubernetes objects,
Pub/Sub messages) are left out. A Seed file's `build` section declares Build triggers and worker
pools, which `groundfog export` writes back.
