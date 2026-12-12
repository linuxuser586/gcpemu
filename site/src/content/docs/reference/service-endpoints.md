---
title: Service endpoints
description: The ports an Instance listens on, how the API gateway routes each API, and the variables that name load balancer and port choices.
sidebar:
  order: 5
---

All Control plane APIs are served by the API gateway (default `127.0.0.1:4562`), under
`/<api>/` (for example `/pubsub/v1/…`, `/iam/v1/…`) and at their native root paths where
unambiguous (`/storage/v1/`, `/dns/v1/`, `/compute/v1/`, `/sql/v1beta4/`).

| Endpoint | Default port |
| --- | --- |
| API gateway | 4562 |
| Cloud Storage | 4443 |
| Pub/Sub | 8085 |
| Artifact Registry (OCI registry) | 4561 |
| Cloud DNS | 5353 (UDP and TCP) |
| Metadata server | 8988 |
| Cloud SQL host ports | 54320 and up |

With `--bind 127.0.0.1` or `localhost` (the default), each of these TCP listeners, the API
gateway's and the Google front end's also listen on `[::1]` at the same port, so a client that
resolves `localhost` to `::1` reaches the Instance and not another process holding the port on all
interfaces (macOS's AirPlay Receiver holds 5000 and 7000). The default ports stay clear of
LocalStack's (4510–4559 and 4566), and `groundfog doctor` names LocalStack when a port moved into that
range is held. `groundfog env` also exports `KUBECONFIG` for GKE clusters: it always names the Admin
kubeconfig in the data directory, whether or not a cluster runs, so its being set doesn't mean a
cluster exists (ADR 0086); `kubectl config get-contexts -o name` prints one context per running
cluster.

## Choosing ports

`--port name=0` picks a free port for one listener and a bare `--port 0` for all of them
(LB and Cloud SQL host ports included); `--port-range 20000-20999` draws those free ports from a
range. The choices are written to `<data-dir>/endpoints.json` and printed by `groundfog env`.

## Load balancer variables

Each load balancer forwarding rule's host listener is printed as
`GROUNDFOG_LB_<PROJECT>_<REGION|GLOBAL>_<NAME>` (for example `GROUNDFOG_LB_MY_PROJ_GLOBAL_WEB`), and
also as `GROUNDFOG_LB_<NAME>` while the name is unique across all projects and scopes
([ADR 0013](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0013-forwarding-rule-env-vars-are-qualified-with-a-short-name-while-unique.md)).
When a second rule takes the name, say a regional `web` beside a global one, `GROUNDFOG_LB_WEB` is
not printed rather than pointing at either rule; it comes back once only one rule has the name.
Two rules whose qualified variables come out the same (`-` and `/` both become `_`) print neither.
The emulator logs a warning when a variable is withheld, and `groundfog doctor` lists it.

To serve endpoints to other machines, see [Serve the LAN](/guides/networking/lan/).
