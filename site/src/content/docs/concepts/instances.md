---
title: Instances and state
description: What an Instance is, Ephemeral and Persistent Instances, the data directory, Seed files, State snapshots, Reset and the emulator clock.
sidebar:
  order: 1
---

## Instance

An **Instance** is one running emulator together with its state: a `groundfog` process, or one
that `emutest` starts inside a test. Two running emulators are always two Instances. An
**Instance name** (`--instance`, default `default`) labels an Instance's configuration, and its
**data directory** holds its certificate authority and the Instance ID that tags every container,
network and volume it makes.

An Instance runs **Services**, each an independently enabled part of a Product, selected by
**Service ID** with `--services` (`gcs`, `pubsub`, `sql`, `gke`, …). A Service brings the Services
it depends on, and a **Runtime Service** (Cloud SQL, GKE, Cloud NAT, Cloud Build) does nothing
without a [container runtime](/guides/running/container-runtime/). The
[coverage matrix](/reference/coverage/) maps Products to Services.

## Ephemeral and Persistent

- An **Ephemeral Instance** keeps no state: it disappears when the Instance stops. It is the
  default under `CI=true` and in `emutest`.
- A **Persistent Instance** keeps its state in its data directory across restarts.

Under `CI=true`, `groundfog` commands take the **CI defaults**: an Ephemeral Instance, JSON logs
and no Web console, each overridden by an explicit setting
([Configuration](/reference/configuration/#ci-defaults)).

A **Containerized Instance** runs in a container itself, such as the
[container image](/guides/running/container-image/), and joins its own networks instead of relying
on the host's.

## Getting to a known state

- A **Seed file** declares the Projects, resources and Fault rules an Instance should contain.
  **Seeding** applies it, idempotently, and at startup finishes before the Instance reports ready
  ([Seed files](/guides/running/seed-files/)).
- A **State snapshot** is a named, saved copy of all of an Instance's state, restored later
  ([State snapshots](/guides/running/state-snapshots/)).
- A **Reset** removes every resource and all data and keeps the configuration. It does not apply
  the Seed file again: to get back to a known state, restore a State snapshot.

## Managed containers

Containers an Instance starts, owns and removes are **Managed containers**: a Cloud SQL instance's
Postgres, a GKE node, the NAT egress proxy. When something else stops or restarts one, say a
restart of the container runtime, it is **disrupted**, and the Instance is not ready until it is
stopped and started. An Instance that did not finish its teardown leaves containers behind; the
next Instance with the same Instance ID **reclaims** them when it starts.

## The emulator clock

The **Emulator clock** is the time an Instance believes it is. `groundfog time advance` moves it
ahead to set off time-driven behaviour, such as lifecycle rules, TTLs and retention, and
`groundfog time reset` sets it back to real time. Setting it back only moves the clock: what an
advance set off stays done. A **Deterministic Instance** has a clock of its own that moves only
when a request arrives, so its IDs and timestamps repeat run to run
([Deterministic Instances](/guides/running/deterministic-instances/)).

## Operations

An **Operation** is GCP's record of asynchronous work on a resource. Every Service's Operations
complete at once unless **Operation latency** is set per Service ID (`--lro-latency gke=20s`). A
GKE cluster or a Cloud SQL instance accepts one mutating Operation at a time, as on GCP.
