---
title: BigQuery emulator
description: 'BigQuery is partial and delegated: groundfog forwards it to the community goccy/bigquery-emulator, and part of the API works through the API gateway.'
---

**Partial (delegated).** groundfog doesn't emulate BigQuery and Google ships no BigQuery emulator.
The community [goccy/bigquery-emulator](https://github.com/goccy/bigquery-emulator) (MIT) can be
delegated to by address, as an [External emulator](/guides/running/external-emulators/), and part
of the API works through the API gateway. groundfog doesn't reimplement BigQuery: query semantics
and limits are that project's, and it can't be a Managed emulator.

```sh
docker run -d -p 9050:9050 ghcr.io/goccy/bigquery-emulator:0.8.1 --project=my-project
groundfog start --external bigquery=localhost:9050
eval "$(groundfog env)"
curl -so bigquery.json "http://$GROUNDFOG_GATEWAY/bigquery/\$discovery/rest?version=v2"
bq --api="http://$GROUNDFOG_GATEWAY/bigquery" --discovery_file=bigquery.json --project_id=my-project ls
```

`bq` fetches its discovery document from the root of `--api`, so give it one with
`--discovery_file`. Client libraries take `http://$GROUNDFOG_GATEWAY/bigquery/` (with the
trailing slash) as their endpoint, e.g. `option.WithEndpoint` in Go; `groundfog env` sets no
variable for BigQuery.

## What works

Tested with goccy/bigquery-emulator 0.8.1, `bq` 2.1.42 and `cloud.google.com/go/bigquery`
v1.86.5 (2026-12):

| Operation | `bq` | Go client |
| --- | --- | --- |
| Create, get, list and delete datasets and tables | works | works |
| Streaming insert (`bq insert`, `Inserter.Put`) | works | works |
| Query (GoogleSQL, named parameters, DML) and read results | works | works |
| Read table data (`bq head`, `Table.Read`) | works | works |
| List jobs | works | not tested |
| Load a local file (`bq load`, `LoaderFrom`) | fails | fails |
| Storage Read and Write APIs (gRPC) | not routed | not routed |

- Loading a local file fails. Upload requests go to `/upload/bigquery/v2/…` at the API gateway's
  root, outside `/bigquery/`, and `bq`'s resumable upload is then sent to the address the
  emulator listens on, which its answer names.
- The Storage Read and Write APIs are gRPC services in `google.cloud.bigquery.storage`, outside
  the `google.bigquery.*` package the gateway forwards, and the emulator serves them on a port of
  its own (9060). Leave the client's Storage Read API off; queries then read results over REST.
- The emulator lists each query's result dataset in `bq ls` alongside your own datasets.

As with every Delegated API, groundfog makes no IAM check for BigQuery and claims no Fidelity for
it.
