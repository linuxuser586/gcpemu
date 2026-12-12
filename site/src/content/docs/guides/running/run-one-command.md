---
title: Run one command against an Instance
description: groundfog run starts an Instance, runs a command with groundfog env's variables, and tears the Instance down, even when the command fails.
sidebar:
  order: 1
---

`groundfog run` does the whole `start --detach`, `eval "$(groundfog env)"`, command, `stop` sequence in one
step, and tears down even when the command fails or is interrupted:

```sh
groundfog run --services gcs,pubsub --seed seed.yaml -- go test ./...
```

`run` hosts the Instance in its own process, as `groundfog start` without `--detach` does, so if `run` is
killed the Instance goes with it. It takes every `start` flag, with two other defaults: the Instance is
Ephemeral (`--ephemeral=false` keeps a Persistent Instance's state), and it logs at `warn`
(`--log-level=info` for the usual level), to stderr. It refuses to start while an Instance with the same
name is running.

The command starts once the Instance is ready, Seeding included. Its environment is the caller's plus the
variables `groundfog env` prints, which win; `--trust` and `--no-universe` mean what they mean for `env`.
Ctrl+C and SIGTERM go to the command, and the Instance, with its Managed containers, is torn down once
the command has exited. `run` exits with the command's code, or 128+*n* on Unix when signal *n* killed it
(a teardown that fails is only a warning). It exits 1 without running the command when there is no
command after `--`, the command can't be found, the Instance fails to start, or it isn't ready within
`--wait-timeout`. To wait for resources too, the command can call
[`groundfog wait`](/guides/running/wait-for-resources/).
