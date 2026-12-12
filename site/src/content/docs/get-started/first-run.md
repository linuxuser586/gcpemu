---
title: First run
description: Start an Instance, point clients at it, check it is ready and stop it.
sidebar:
  order: 2
---

```sh
groundfog start --detach --services gcs,pubsub --seed seed.yaml
eval "$(groundfog env)"       # STORAGE_EMULATOR_HOST, PUBSUB_EMULATOR_HOST, GCE_METADATA_HOST, …
groundfog status
groundfog tofu-provider --project my-project   # provider "google" block with Endpoint overrides
                                               # (--beta adds a "google-beta" block)
groundfog console              # the Web console in the default browser
groundfog stop
```

`--services` picks the Services to run, by Service ID (the default is all of them), and `--seed`
applies a [seed file](/guides/running/seed-files/) before the Instance reports ready.
[`groundfog env`](/get-started/env/) prints the variables that point clients at it.

Other commands: `wait --for KIND=TARGET` (see [Wait for resources](/guides/running/wait-for-resources/)),
`reset`, `logs [service] [--requests]`, `time show|advance 24h|reset`, `hosts`,
`fault add|list|enable|disable|clear`, `snapshot save|restore|list|delete`, `export` (the
resources as a seed file), `doctor`, `prune`, `version`, `admin openapi` (the OpenAPI document of the
`/_emu/v1/` admin API, also served at `/_emu/v1/openapi.yaml`), and `admin token`. The
[CLI reference](/reference/cli/) lists every command and flag.

## The emulator clock

`groundfog time advance` moves the emulator clock ahead of real time and runs what that sets off
(lifecycle rules, TTLs, retention). `groundfog time show` prints the clock and its offset without moving
it. `groundfog time reset`, and `groundfog reset` too, set the offset back to zero. That only moves the
clock: what an advance set off stays done, and undoing it is what
[`snapshot restore`](/guides/running/state-snapshots/) is for. A clock left ahead makes V4 signed
URLs made with the real time fail as `ExpiredToken` once the offset passes their TTL.

## Readiness

`groundfog status --ready` exits non-zero, and says why, until every Service is ready. It also fails, naming
them, while Managed containers that something other than the Instance stopped or restarted (a restart
of the container runtime, `docker stop` or `docker restart`) are down or have lost their setup: stop and
start the Instance to bring them back.

## Stopping

`groundfog stop` succeeds only once the Instance's process has exited and `stop` has confirmed it, so
nothing will write to its data directory again and a script can delete or reuse it. It waits for the
process of the Instance it reached, not the one in `groundfog.pid`, which a crash can leave behind, and
it never kills the process. A Containerized Instance, or any Instance in a container with its own PID
namespace, has a process the host cannot watch: `stop` still asks it to shut down, then exits non-zero
and says the exit is unconfirmed. To know it has exited, wait for its container (`docker wait`).

To start an Instance, run one command against it and tear it down in one step, use
[`groundfog run`](/guides/running/run-one-command/).
