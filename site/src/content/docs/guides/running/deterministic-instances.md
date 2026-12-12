---
title: Deterministic Instances
description: Reproducible IDs and timestamps, for golden-file tests.
sidebar:
  order: 5
---

`--deterministic` (`emutest.WithDeterministic()`) makes generated IDs and timestamps the same run
to run, for golden-file tests. The clock starts at 2026-01-01T00:00:00Z and moves 1 ms each time
an API request arrives; every timestamp within one request is the same, and real time passing
never moves it. `groundfog time advance` still moves it on purpose, and `groundfog time reset` takes that
back off.

The guarantee holds for a client
that sends one API request at a time. Console and admin API traffic (`/_emu/`) does not move the
clock, so it does not affect the output. Operations with no `--lro-latency` come back `DONE` from
the call that started them. Operations backed by runtime containers (GKE clusters, Cloud SQL
instances, backups, imports and exports) and any operation once latency is configured are outside
the guarantee, and so are Delegated Projects: the guarantee covers local Projects only. It also
covers only runs that start empty. A restart on a `--data-dir` that holds state starts the clock and
the ID counter again, so new timestamps can be older than stored ones and new IDs can repeat them.
