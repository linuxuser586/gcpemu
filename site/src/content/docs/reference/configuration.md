---
title: Configuration
description: groundfog.yaml keys, GROUNDFOG_* environment variables and flags, their precedence, the CI defaults and the IAM enforcement level.
sidebar:
  order: 3
---

Flags > `GROUNDFOG_*` env vars > `groundfog.yaml` > defaults. `--config` names the config file
(default `groundfog.yaml` in the current directory), and every command takes `--instance` and
`--data-dir` ([CLI reference](/reference/cli/)).

## CI defaults

Under `CI=true`, `groundfog` commands default to `--ephemeral`, JSON logs and no Web console; an
explicit flag, env var or config file setting wins. An `emutest` Instance does not take these
defaults: it logs text and serves the Web console in CI too.

## IAM enforcement

The IAM enforcement level is `audit` by default (`--iam-mode off|audit|enforce`);
`PUT /_emu/v1/iam/enforcement` with `{"level":"enforce"}` switches it while the Instance runs.
Under `enforce` the API gateway refuses failed credentials with 401 `ACCESS_TOKEN_TYPE_UNSUPPORTED`:
an unknown Bearer token (the scheme in any case), a bare `Bearer`, or an Authorization header in
any other scheme, unless the Service it reaches verifies that scheme itself, as Cloud Storage does
V4 signatures on its XML API
([ADR 0093](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0093-services-claim-the-authorization-schemes-they-verify.md)).
Under `audit` and `off` they are the Default principal's.

IAM v2 deny policies (`google_iam_deny_policy`, `/iam/v2/policies/…/denypolicies`) are checked
before any allow policy and bind every Principal they name, the Default principal included;
internal calls with no Principal are exempt. Under `audit` a denied call is logged and allowed.
Denial conditions on `request.time` and `resource.*` are evaluated; conditions on resource tags
are refused, since the emulator has no tags. [Projects and IAM](/concepts/projects-and-iam/)
explains Principals and the Default principal.

## Keys, variables and flags

Every `groundfog.yaml` key, the variable that sets it and the `groundfog start` flag, generated from
the configuration the binary reads. A map value is written `key=value,key=value` in a variable or
flag, and a list value comma-separated.

<!-- BEGIN GENERATED: config keys (just site-docs) -->

| groundfog.yaml | Variable | Flag | Value | Description |
| --- | --- | --- | --- | --- |
| `instance` | `GROUNDFOG_INSTANCE` | `--instance` | string | instance name (default `"default"`) |
| `dataDir` | `GROUNDFOG_DATA_DIR` | `--data-dir` | string | instance data directory (default $XDG\_STATE\_HOME/groundfog/&lt;instance&gt;, else ~/.local/state/groundfog/&lt;instance&gt;, or %LOCALAPPDATA%\\groundfog\\&lt;instance&gt; on Windows) |
| `ephemeral` | `GROUNDFOG_EPHEMERAL` | `--ephemeral` | bool | keep state in memory and data in a temp dir removed on exit |
| `services` | `GROUNDFOG_SERVICES` | `--services` | list | Service IDs to run (default all): iam,compute,dns,certs,ar,pubsub,secrets,gcs,sql,gke,lb,cdn,nat,build |
| `bind` | `GROUNDFOG_BIND` | `--bind` | string | address to bind listeners to (default `"127.0.0.1"`) |
| `iUnderstandThisIsInsecure` | `GROUNDFOG_I_UNDERSTAND_THIS_IS_INSECURE` | `--i-understand-this-is-insecure` | bool | allow non-loopback bind with IAM off |
| `ports` | `GROUNDFOG_PORTS` | `--port` | map | port overrides, e.g. gateway=0,gcs=4443; a bare 0 makes every listener pick a free port |
| `portRange` | `GROUNDFOG_PORT_RANGE` | `--port-range` | string | LO-HI range that free ports are picked from, e.g. 20000-20999 |
| `iamMode` | `GROUNDFOG_IAM_MODE` | `--iam-mode` | string | IAM enforcement level: off, audit, enforce (default `"audit"`) |
| `defaultPrincipal` | `GROUNDFOG_DEFAULT_PRINCIPAL` | `--default-principal` | string | principal for unauthenticated requests (default `"user:dev@example.com"`) |
| `logFormat` | `GROUNDFOG_LOG_FORMAT` | `--log-format` | string | log format: text or json (default `"text"`) |
| `logLevel` | `GROUNDFOG_LOG_LEVEL` | `--log-level` | string | log level (default `"info"`) |
| `lroLatency` | `GROUNDFOG_LRO_LATENCY` | `--lro-latency` | map | Operation latency per Service ID, e.g. gke=20s or \*=1s (default instant) |
| `deterministic` | `GROUNDFOG_DETERMINISTIC` | `--deterministic` | bool | run a Deterministic Instance: reproducible IDs and a fake clock |
| `strictProjects` | `GROUNDFOG_STRICT_PROJECTS` | `--strict-projects` | bool | require projects to be declared |
| `projects` | `GROUNDFOG_PROJECTS` |  | list | Projects the Instance declares at start, as a seed file's `projects` do. With strictProjects, only declared Projects exist. |
| `seed` | `GROUNDFOG_SEED` | `--seed` | string | seed file to apply before reporting ready |
| `waitTimeout` | `GROUNDFOG_WAIT_TIMEOUT` | `--wait-timeout` | duration | readiness timeout for --detach, run and CI (default `2m0s`) |
| `dnsNoForward` | `GROUNDFOG_DNS_NO_FORWARD` | `--dns-no-forward` | bool | do not forward unknown DNS names to the host resolver |
| `offline` | `GROUNDFOG_OFFLINE` | `--offline` | bool | never reach the internet |
| `natReject` | `GROUNDFOG_NAT_REJECT` |  | bool | Cloud NAT rejects egress it doesn't allow at once (TCP reset or ICMP unreachable) instead of dropping it silently as GCP does, for fast tests. |
| `natSinkResponse` | `GROUNDFOG_NAT_SINK_RESPONSE` |  | string | What the offline NAT sink answers HTTP requests with: `STATUS` or `STATUS:BODY` (default `503:groundfog offline: egress blocked`). |
| `defaultProject` | `GROUNDFOG_DEFAULT_PROJECT` |  | string | The project ID the metadata server reports (default `groundfog-project`). |
| `metadataServiceAccount` | `GROUNDFOG_METADATA_SERVICE_ACCOUNT` |  | string | The metadata server's default service account email (default: the project's Compute Engine default service account). |
| `hostMode` | `GROUNDFOG_HOST_MODE` | `--host-mode` | bool | serve real Google hostnames to host processes via the host-mode container and its DNS (Linux hosts only, not on a VM runtime such as Docker Desktop; see groundfog env and groundfog hosts) |
| `cdnCacheSize` | `GROUNDFOG_CDN_CACHE_SIZE` |  | string | The Cloud CDN cache's size limit, e.g. `1GiB`, `512MiB` or a byte count (default 1 GiB). |
| `console` | `GROUNDFOG_CONSOLE` | `--console` | bool | serve the Web console under /console on the API gateway (default false when CI=true) (default `true`) |
| `lbBind` | `GROUNDFOG_LB_BIND` | `--lb-bind` | list | also serve load balancing (forwarding rules and GKE LoadBalancer Services) on this address (repeatable), e.g. a LAN IP; nothing else is exposed |
| `gkeBind` | `GROUNDFOG_GKE_BIND` | `--gke-bind` | list | also serve every GKE cluster's Kubernetes API on this address (repeatable), e.g. a LAN IP; it then accepts only real credentials |
| `gkeMaxNodes` | `GROUNDFOG_GKE_MAX_NODES` | `--gke-max-nodes` | number | the Node limit: the most GKE nodes this Instance runs, across all clusters, Standard and Autopilot alike (default `5`) |
| `gkeImageGcFreeSpace` | `GROUNDFOG_GKE_IMAGE_GC_FREE_SPACE` | `--gke-image-gc-free-space` | string | keep this much free on the Runtime disk, where the container runtime keeps its volumes and images (default 10GiB): below it, remove unused GKE node images across every node, oldest-used first; 0 turns it off |
| `gkeImageGcBackingPath` | `GROUNDFOG_GKE_IMAGE_GC_BACKING_PATH` | `--gke-image-gc-backing-path` | string | a path on the host file system that holds a VM runtime's Runtime disk as a file (the Backing volume), whose free space the GKE node image GC floor also keeps (default: looked up for Docker Desktop, Podman machine, Colima and OrbStack) |
| `arBind` | `GROUNDFOG_AR_BIND` | `--ar-bind` | list | also serve the Artifact Registry registry on this address (repeatable), e.g. a LAN IP, over TLS and to authenticated callers only |
| `gfeBind` | `GROUNDFOG_GFE_BIND` | `--gfe-bind` | list | also serve the Google front end (storage.googleapis.com, oauth2.googleapis.com, LOCATION-docker.pkg.dev, ...) on port 443 of this address (repeatable), e.g. a LAN IP, to authenticated callers only |
| `sqlBind` | `GROUNDFOG_SQL_BIND` | `--sql-bind` | list | also serve every Cloud SQL instance with a public IP on this address (repeatable), e.g. a LAN IP; Postgres password and IAM authentication apply |
| `linkBind` | `GROUNDFOG_LINK_BIND` | `--link-bind` | list | also serve the link protocol on port 4511 of this address (repeatable), e.g. a LAN IP, over mutual TLS to Instances this one paired with (see groundfog link) |
| `linkDiscover` | `GROUNDFOG_LINK_DISCOVER` | `--link-discover` | list | also list the Instance whose --link-bind is this address (host, or host:port; repeatable) in `groundfog link discover`, where multicast doesn't reach, as on container networks and in CI |
| `linkMdnsPort` | `GROUNDFOG_LINK_MDNS_PORT` |  | number | The port Instances advertise and browse on over mDNS (default 5353). Instances on another port find only each other. |
| `external` | `GROUNDFOG_EXTERNAL` | `--external` | map | delegate an API no Service serves to the External emulator at host:port, keyed by API name, e.g. firestore=localhost:8080, or with =managed run Google's emulator for firestore, datastore, spanner or bigtable as a container, keeping firestore's and datastore's data across a clean stop and the others' in memory only; the first start pulls an image of over 1 GB (repeatable) |
| `adminToken` | `GROUNDFOG_ADMIN_TOKEN` |  | string | The Admin token when the API gateway is bound beyond loopback, at least 32 characters (default: a random one per start). It has no flag, so that it never shows in a process listing. |
| `vmRuntime` | `GROUNDFOG_VM_RUNTIME` | `--vm-runtime` | string | for a Containerized Instance: whether the runtime runs in a VM, so LoadBalancer Services are served on this container's published --port-range ports: auto, true or false (default `"auto"`) |
| `loopbackAliases` | `GROUNDFOG_LOOPBACK_ALIASES` | `--loopback-aliases` | string | for a Containerized Instance on a VM runtime: whether Cloud SQL instances may use the host's loopback aliases 127.0.0.2-127.0.0.254: auto (Docker Desktop only), true or false (default `"auto"`) |
| `containerized` | `GROUNDFOG_CONTAINERIZED` | `--containerized` | string | whether this is a Containerized Instance when the container runtime can't tell: auto (the container marker files decide), true or false (a container on the host's network); the runtime's answer wins (default `"auto"`) |
| `build.concurrency` | `GROUNDFOG_BUILD_CONCURRENCY` | `--build-concurrency` | number | how many Cloud Builds run at once; the rest wait QUEUED (default `4`) |

<!-- END GENERATED: config keys -->

## Other variables

These are read outside `groundfog.yaml`:

| Variable | Read by | Meaning |
| --- | --- | --- |
| `CI` | every command | `true` turns on the [CI defaults](#ci-defaults) |
| `GROUNDFOG_TEST_LOG` | `emutest` | `1` shows the emulator's logs in the test output |
| `GROUNDFOG_TEST_LOG_DIR` | `emutest` | keeps each Instance's debug log in a file there, named after its test |
| `GROUNDFOG_TEST_CLUSTERS` | `emutest` | how many GKE clusters tests run at once (default 2) |
| `GROUNDFOG_AGENT_BINARY` | `groundfog start` | a static linux `groundfog` binary to copy into containers as the Sidecar agent, when the host's own executable isn't one for the runtime's architecture ([Container runtime](/guides/running/container-runtime/)) |

`groundfog env` prints the variables clients read, such as `GROUNDFOG_GATEWAY`,
`GROUNDFOG_REGISTRY`, `GROUNDFOG_CA_FILE`, `GROUNDFOG_HOST_MODE_IP`, `GROUNDFOG_LB_*`,
`GROUNDFOG_GKE_*` and `GROUNDFOG_SQL_*` ([Point clients at an Instance](/get-started/env/)). The
[acceptance suites](/project/acceptance-suites/) read their own `GROUNDFOG_*` variables.
