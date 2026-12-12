---
title: Web console
description: The browser UI an Instance serves for inspecting and operating its Services, offline.
sidebar:
  order: 6
---

The API gateway serves the Web console at `http://127.0.0.1:4562/console/`; `groundfog console`
opens it. It calls only the public APIs and the admin API, and works offline. It acts as
the default principal until you pick another user or service account in the header's
principal switcher, so the views show what IAM allows that principal (try it with
`--iam-mode enforce`). The choice is kept per browser and is not part of a shared link.

`--console=false` turns it off; under `CI=true` a `groundfog` command leaves it off unless `--console`
is passed. `just build` builds it when `pnpm` is on PATH (Node.js 26); without it the binary serves
a "console not built" page.

It works behind an authenticating reverse proxy on the same origin, such as oauth2-proxy, since
its requests carry the proxy's session cookie; the API gateway drops cookies from public API
requests ([ADR 0052](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0052-the-api-gateway-drops-cookies-from-public-api-requests.md)).
A proxy on another origin is not supported. When the API gateway is bound beyond loopback, the
console needs the admin token ([Serve the LAN](/guides/networking/lan/)).

## Views

- **GKE.** It reaches GKE clusters' Kubernetes objects and pod logs through the Connect gateway
  (`/connectgateway/v1/projects/P/locations/L/gkeMemberships/CLUSTER/...`, see
  [ADR 0002](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0002-kubernetes-api-through-connect-gateway.md)),
  which `kubectl` can use too.
- **Cloud SQL.** Its query runner uses `instances.executeSql` (the Data API), so an instance needs
  `settings.dataApiAccess` set to `ALLOW_DATA_API`; statements run read-only unless unticked.
  Unlike Cloud SQL, the emulator lets `executeSql` name a built-in user without a password.
- **Load balancing.** Its Load Balancer view reads each forwarding rule's local listener from
  `GET /_emu/v1/lb/listeners`, and "test a URL" asks `POST /_emu/v1/lb/route` which route and
  backend of a URL map would serve a host, path and headers, without sending the request.
  Its traffic tab (`/console/lb/traffic`, filtered by `?host=` and `?path=`) traces each request
  live from the request log, whose `lb` entries carry the matched route, backend, network endpoint, cache
  status and backend latency; it shows the newest 500 that match.
- **Cloud CDN.** It treats a backend service or bucket with `enableCdn` as an origin: adding,
  editing and removing one patches its `cdnPolicy` and `enableCdn`, and invalidation is
  `urlMaps.invalidateCache`. Each origin's cached entries and hit ratio come from
  `GET /_emu/v1/cdn` and `GET /_emu/v1/cdn/entries`, and "Purge all" is `POST /_emu/v1/cdn/purge`;
  hit and miss totals survive a purge and are cleared by `groundfog reset`.
- **Artifact Registry.** It lists repositories in every location by asking each one in turn, as
  the API lists one location at a time. Deleting a digest deletes the tags on it too
  (`versions.delete` with `force`). Pull commands name `LOCATION-docker.pkg.dev` when Host mode is
  ready and the registry port (`127.0.0.1:4561/LOCATION-docker.pkg.dev/...`) otherwise.
- **Cloud DNS.** It edits record sets only through `changes.create` (an edit deletes and re-adds
  the record set in one change), and deleting a zone first deletes its record sets in one change.
  Its query box asks `GET /_emu/v1/dns/query?name=N&type=T[&network=projects/P/global/networks/V]`,
  which sends the query to the Instance's DNS server, from the host or as a client on that VPC
  network, so private zones answer only on the networks they are bound to.
- **Cloud NAT.** It edits a NAT gateway by patching its router's `nats[]` with the whole list;
  port usage is `routers.getNatMappingInfo`. Its translation log (`/console/nat/translations`,
  filtered by `?src=`, `?dst=` and `?outcome=`) reads the request log's `nat` entries, which carry
  each connection's source, destination, workload and NAT IP and port. The offline sink switch is
  `GET`/`PUT /_emu/v1/nat/sink`; it lasts until the Instance stops.
- **IAM.** It edits the policy of a Project, service account, bucket, topic, subscription, AR
  repository, secret, subnetwork or TLS policy through that resource's own `setIamPolicy`, carrying
  the etag it read. Its policy simulator gets a token for the chosen Principal from the OAuth2
  refresh token grant (the emulator takes `user:EMAIL` or `serviceAccount:EMAIL` as the refresh
  token; under `enforce` a Workload caller is refused the grant with `invalid_grant`, ADR 0092),
  calls the resource's `testIamPermissions` with it and revokes it. The IAM enforcement
  level is switched with `PUT /_emu/v1/iam/enforcement` until the Instance stops.
- **IAM audit.** Its audit view (`/console/iam/audit`, filtered by `?q=` and
  `?status=missing|granted`) lists `GET /_emu/v1/iam/denials`: every call IAM found the caller
  lacking a permission for, once per Principal, permission and resource, with the smallest
  predefined role that grants it and the Project owning the resource. Grant binds that role on that
  Project through its `setIamPolicy`. A call an IAM v2 deny policy refused is listed separately,
  naming the policy (`denyPolicy`) and no role, since no grant overrides a deny. The log lives in
  memory until the Instance stops or is reset; `DELETE /_emu/v1/iam/denials` clears it.
- **Fault rules.** Its Fault rules view (`/console/faults`, filtered by `?service=` and `?q=`) lists
  `GET /_emu/v1/faults` with each rule's hit count, adds rules with `POST /_emu/v1/faults`, and
  enables or disables one with `PATCH /_emu/v1/faults/ID` and `{"disabled": true|false}`, as
  `groundfog fault enable|disable ID` do. A disabled rule keeps its hit count and does not fire; a
  seed file's rule may start with `disabled: true`.
- **Request log.** Its Request log view (`/console/requests`, filtered by `?service=`, `?method=`,
  `?principal=`, `?status=` and `?resource=`) tails `GET /_emu/v1/requests` live, newest first, and
  keeps up to 100,000 rows in the browser. A status filter is a number (`404`), a class (`5xx`) or a
  code name (`NOT_FOUND`). Expanding an entry reads `GET /_emu/v1/requests/ID`, which adds the
  request and response bodies. The Instance keeps the first 16 KiB of each API call's bodies, and a
  unary gRPC message as protojson, for as long as the entry stays among the last 2,000 it logs.
- **State.** Its State view (`/console/state`) saves, restores and deletes
  [State snapshots](/guides/running/state-snapshots/), resets the Instance, applies a seed file
  chosen or pasted into it (`POST /_emu/v1/seed` with the YAML as the body; it may name no files,
  so give file content inline or apply the seed by path), and downloads the Instance's resources as
  a seed file (`GET /_emu/v1/seed`, as `groundfog export` prints). An exported seed file holds
  Projects, each Service's resources and the Fault rules, with GCS object content inline;
  server-assigned fields and data plane contents (Postgres rows, Kubernetes objects, Pub/Sub
  messages) are left out.

The [Admin API reference](/reference/admin-api/) lists every `/_emu/v1/` operation the console
uses.
