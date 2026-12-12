---
title: State snapshots
description: Save all of an Instance's state and restore it later, as a fast test fixture.
sidebar:
  order: 3
---

`groundfog snapshot save NAME` saves all of a running Instance's state, and `snapshot restore NAME`
puts it back, undoing everything done since. A snapshot holds the control-plane store, GCS and
Artifact Registry blobs, and a `pg_dumpall` of every Cloud SQL instance with its backup files.
`snapshot list` and `snapshot delete NAME` manage them. Snapshots live in the instance dir under
`snapshots/`, beside the data directory, so an Ephemeral Instance's snapshots outlive it and a
later Instance of the same name restores them. That makes a snapshot a fast test fixture:

```sh
groundfog start --detach --seed fixtures.yaml && groundfog snapshot save clean
# ... run a test ...
groundfog snapshot restore clean   # instead of re-seeding
```

Saving needs a quiet Instance: it fails while a Service is still starting, an Operation is
running, a Cloud SQL instance is stopped, or clients keep changing state during the save. Image
pulls through the GKE nodes' registry mirror only fill a cache, so they don't stop a save.
Restoring keeps configuration, Fault rules and the Emulator clock, with any offset `time advance`
put on it.

A RUNNING GKE cluster keeps its Kubernetes objects and its cluster CA: its k3s datastore is
saved, and its nodes rejoin and pull their images again. PersistentVolume contents are not saved,
so volumes come back empty, and a cluster that is not RUNNING at save time comes back with a fresh
data plane.

The Managed emulators' data is in a snapshot for Firestore and Datastore, but not for Spanner or
Bigtable ([External emulators](/guides/running/external-emulators/)). The Web console's State view
saves, restores and deletes snapshots too ([Web console](/guides/running/web-console/)).
