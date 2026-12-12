---
title: External emulators
description: Send Firestore, Datastore, Spanner and Bigtable through the API gateway to Google's emulators, by address or as Managed emulators the Instance runs.
sidebar:
  order: 9
---

Firestore, Datastore, Spanner and Bigtable are not emulated, but Google ships emulators for them.
`--external <api>=<host:port>` (repeatable; `external` / `GROUNDFOG_EXTERNAL`, e.g.
`firestore=localhost:8080,spanner=localhost:9010`) makes the API gateway forward that API to such
an External emulator, or to any server speaking the API's wire format, so clients use one address
and Host mode covers the API too
([ADR 0027](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0027-instances-delegate-whole-projects-to-paired-instances.md)).
The key is the API name, the first label of its `googleapis.com` host. An API that a running
Service serves can't be delegated: `--external storage=…` fails at start because `gcs` serves it,
while `--external pubsub=…` works with `--services` leaving out `pubsub`.

```sh
gcloud emulators firestore start --host-port=localhost:8080 &
docker run -d -p 9010:9010 gcr.io/cloud-spanner-emulator/emulator
groundfog start --external firestore=localhost:8080 --external spanner=localhost:9010
eval "$(groundfog env)"
```

## Managed emulators

Or let the Instance run Google's emulator itself: `--external <api>=managed` (e.g.
`GROUNDFOG_EXTERNAL=firestore=managed,spanner=managed`) starts it as a Managed emulator, a container
the Instance owns, for `firestore`, `datastore`, `spanner` or `bigtable`, and no other API
([ADR 0029](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0029-instances-run-googles-emulators-as-managed-emulators.md)).

```sh
groundfog start --external firestore=managed --external spanner=managed
eval "$(groundfog env)"
```

- Firestore and Bigtable run from Google's `gcr.io/google.com/cloudsdktool/google-cloud-cli`
  image at a pinned `-emulators` tag, Datastore runs the Firestore emulator in Datastore mode
  from the same image, and Spanner runs from `gcr.io/cloud-spanner-emulator/emulator` at a
  pinned tag. Each API gets its own container. The first start pulls the images: the
  `google-cloud-cli` emulators image is over 1 GB, and the Instance is not ready until the pull
  is done and each emulator accepts connections. `/_emu/v1/ready` names the one it waits for
  (`managed-emulator/firestore`).
- A Managed emulator has no address on the host or the LAN: clients reach it only through the API
  gateway, exactly as an External emulator configured by address, with no IAM check. Spanner's
  REST requests go to its emulator's REST port.
- **Firestore's and Datastore's data survives a clean stop; Spanner's and Bigtable's does not.**
  When a Persistent Instance stops cleanly, it exports each Firestore and Datastore database its
  clients used into its data directory, and imports them when it starts again, before it is
  ready; State snapshots hold that data too
  ([ADR 0036](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0036-firestore-and-datastore-managed-emulators-keep-their-data.md)).
  If the export fails, for example because the container was stopped behind the Instance's back, the
  data saved at the stop before is kept and anything written since is lost. Spanner's and
  Bigtable's emulators are in memory only: a Persistent Instance loses their data on every stop
  and logs which ones at start, and State snapshots don't hold it. Reset clears every Managed
  emulator's data, saved data included.
- It needs a container runtime. With none, the Instance still starts and is ready, and the API
  answers UNAVAILABLE saying the runtime is missing, as `groundfog doctor` does. One that the runtime
  stops or restarts behind the Instance's back is a Disrupted container. In Go tests,
  `emutest.WithExternal("firestore", "managed")` does the same as the flag.

## How requests reach them

- gRPC, streaming included, goes through as it comes, for the API's `google.<api>.*` services
  and for `google.longrunning` calls naming one of its Operations (a Spanner database's, say).
  REST goes through under `/<api>/` on the API gateway, with the prefix taken off, and Firestore's
  and Datastore's REST paths also at the gateway's root, where their clients send them to
  `FIRESTORE_EMULATOR_HOST` and `DATASTORE_EMULATOR_HOST`. The External emulator must serve REST
  on the same address for REST clients: Spanner's emulator serves REST on a port of its own, so
  delegate it for gRPC clients.
- `groundfog env` points `FIRESTORE_EMULATOR_HOST`, `DATASTORE_EMULATOR_HOST`,
  `SPANNER_EMULATOR_HOST`, `BIGTABLE_EMULATOR_HOST` or `PUBSUB_EMULATOR_HOST` at the API gateway
  for the APIs delegated. In Go tests, `emutest.WithExternal("firestore", addr)` does the same as
  the flag.
- In Host mode, and on `--gfe-bind`, the Google front end also serves the API's real hostnames
  (`firestore.googleapis.com`; for Bigtable also `bigtableadmin.googleapis.com`), so clients
  need no Endpoint override. On `--gfe-bind` a request still needs credentials the Instance
  issued before it is forwarded.
- No IAM check is made for a Delegated API and the emulator claims no Fidelity for it: whatever
  the External emulator does is what clients get. Reset, State snapshots, Fault injection and
  the Request log leave Delegated APIs out, except that Reset clears a Managed emulator's data.
- An External emulator that can't be reached answers UNAVAILABLE, naming the API and its
  address. The Instance stays ready without one configured by address. `groundfog doctor` reports each External emulator,
  and so do the Web console's dashboard and `GET /_emu/v1/external`.

## BigQuery

BigQuery is partial and delegated: see the [BigQuery emulator](/guides/products/bigquery/) page
for what works through a community emulator.
