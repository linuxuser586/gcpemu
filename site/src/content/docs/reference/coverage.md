---
title: Coverage matrix
description: Which Google Cloud Products groundfog emulates, at which Fidelity, and which APIs it delegates to other emulators.
sidebar:
  order: 1
tableOfContents:
  maxHeadingLevel: 2
---

groundfog promises fourteen Products (the SRS's scope). Each is implemented by one or more
Services, which `--services` selects by Service ID. The Fidelity columns say how close each
behaviour is to GCP: **Real** means the actual software runs, **Faithful** means it is
reimplemented to match GCP and checked by the Conformance suite, and **Recorded** means the API
accepts, stores and returns it with no effect ([Fidelity](/concepts/fidelity/)). Anything else
answers `UNIMPLEMENTED` (gRPC) or HTTP 501 naming the field or method.

<!-- BEGIN GENERATED: coverage (just site-docs) -->

| Product | Status | Services | Real | Faithful | Recorded only |
| --- | --- | --- | --- | --- | --- |
| [IAM](/guides/products/iam/) | Implemented | `iam` | — | Policies, roles, tokens, impersonation, metadata server | Org policy, recommender, audit logs as a separate API |
| [Cloud DNS](/guides/products/cloud-dns/) | Implemented | `dns` | DNS server | Zones, record sets, changes, DNSSEC keys and signing (online, with minimally covering denial; ADR 0100) | Anycast name servers, DNSSEC key rotation and `transfer` state, zone walking through NSEC/NSEC3 |
| [Artifact Registry](/guides/products/artifact-registry/) | Implemented | `ar` | OCI registry | AR API, auth | Vulnerability scanning, CMEK |
| [Cloud Storage](/guides/products/cloud-storage/) | Implemented | `gcs` | Byte storage | JSON/XML API, generations, preconditions, signed URLs, notifications, managed folder IAM | Storage classes, location/dual-region, Autoclass, CMEK, legacy ACLs (IAM alone grants access) |
| [Pub/Sub](/guides/products/pubsub/) | Implemented | `pubsub` | — | Delivery, ordering, DLQ, filters, push, exactly-once | Message storage policy, CMEK |
| [Cloud SQL for PostgreSQL](/guides/products/cloud-sql/) | Implemented | `sql` | PostgreSQL | Admin API, connectors, IAM auth, flags | Tier/CPU/RAM, HA failover, maintenance, Query Insights |
| [GKE](/guides/products/gke/) | Implemented | `gke` | Kubernetes, container runtime, pod networking, Secrets Store CSI driver | Cluster API, node pools, Autopilot node provisioning, settings and Workload restrictions, the Autopilot compatibility check, Workload Identity, NEG sync, private nodes, Gateway API CRD install, Secret Manager add-on and secret synchronization, system metrics (`monitoringConfig` `SYSTEM_COMPONENTS`) over OTLP, the managed collector, managed Prometheus scraping | Machine types (except the allocatable of Autopilot nodes), autoscaling bounds, Autopilot compute classes and Spot selectors, Autopilot compatibility auditing, maintenance windows, logging config, monitoring config other than `SYSTEM_COMPONENTS` and managed Prometheus |
| [Application Load Balancer](/guides/products/load-balancing/) | Implemented | `lb`, `certs` | HTTP/TLS proxying | URL map semantics, custom error responses on global external Application Load Balancers, health checks, backend mTLS, managed-cert lifecycle | Global anycast, regional failover, capacity scaler, Cloud Armor, custom error response policies on other load balancers |
| [Cloud CDN](/guides/products/cloud-cdn/) | Implemented | `cdn` | HTTP cache | Cache modes, keys, TTLs, invalidation, signed URLs | Edge locations, cache fill between PoPs |
| [Cloud NAT](/guides/products/cloud-nat/) | Implemented | `nat` | Packet egress | Coverage rules, port allocation reporting, logging | Exact port-allocation algorithm, NAT IP reputation |
| [Secret Manager](/guides/products/secret-manager/) | Implemented | `secrets` | — | Secrets, versions, aliases, expiry, delayed destruction, event notifications, managed rotation of Cloud SQL credentials | Replication policy, CMEK, the secret's own identity (`policy_member`) |
| [Cloud Build](/guides/products/cloud-build/) | Implemented | `build` | Build steps, Docker daemon | Builds API, Build triggers, substitutions, secrets, logs in Cloud Storage, `cloud-builds` notifications | Machine type, disk size, worker pools, logging mode, SCM-event triggers. Unlike GCP, Builds share one image cache (ADR 0016), steps are not on the `cloudbuild` network themselves, and steps reach the metadata server at the Build agent's address (`GCE_METADATA_HOST`), not 169.254.169.254 |
| Cloud Run | Planned | — | Containers, HTTP serving | Admin API (v1 and v2), revisions, traffic splits and tags, concurrency, scale to zero and instance bounds, ingress, invoker IAM, jobs | CPU and memory limits, CPU allocation, execution environment, session affinity, VPC egress settings, startup CPU boost |
| Compute Engine | Planned | — | Guest processes, startup scripts, declared containers | Instances API, metadata server, internal networking, instance templates, managed instance group target size and autohealing, IAP tunnels, ingress firewall rules for VMs | Machine type, disk size and type, external IPs, access scopes, CPU platform, scheduling and live migration, OS Login, autoscalers. Unlike GCP, a VM has no kernel of its own (ADR 0040) |

Supporting Services, which implement the resources Products share:

- `compute`: VPC networks, subnetworks, firewall rules, routes, addresses, routers and NEGs

## Delegated APIs

groundfog doesn't emulate these. The API gateway forwards them to an
[External emulator](/guides/running/external-emulators/), and groundfog makes no IAM check for them and
claims no Fidelity.

| API | Status | Managed emulator |
| --- | --- | --- |
| `bigtable` | Delegated | yes (`--external bigtable=managed`) |
| `datastore` | Delegated | yes (`--external datastore=managed`) |
| `firestore` | Delegated | yes (`--external firestore=managed`) |
| `spanner` | Delegated | yes (`--external spanner=managed`) |
| [`bigquery`](/guides/products/bigquery/) | Partial (delegated) | no |

<!-- END GENERATED: coverage -->

## By Service

Milestones **M1** (core, IAM, Cloud Storage, Pub/Sub, Cloud DNS, Artifact Registry),
**M2** (compute networking, Cloud SQL, GKE, Cloud NAT) and **M3** (Application Load Balancer,
Cloud CDN, backend mTLS, Certificate Manager, Host mode) are implemented. The full SRS 11.2
[Reference stack](/project/acceptance-suites/#reference-stack-srs-112) (steps 1–10) passes on linux/amd64 (`just e2e`).

| Area | Package | Highlights |
| --- | --- | --- |
| Core | `internal/…` | CLI, API gateway (REST + gRPC on one port), admin API, store (memory/bbolt), seed files, fault injection, request log |
| IAM | `services/iam` | Service accounts and keys, roles, policies with conditions, IAM v2 deny policies on projects, audit/enforce, OAuth2 token endpoint, IAM Credentials, metadata server, STS/WIF (OIDC exchange; AWS and SAML providers managed only), Service Usage (enabled APIs per project) |
| Cloud Storage | `services/gcs` | JSON + XML APIs, resumable uploads, generations/preconditions, checksums, V4 signed URLs, notifications, lifecycle, HMAC, legacy ACLs, managed folders with IAM |
| Pub/Sub | `services/pubsub` | gRPC + REST, streaming pull, ordering, DLQ, filters, push with OIDC, exactly-once, snapshots/seek, schemas; Cloud Monitoring's subscription metrics (`num_undelivered_messages`, `oldest_unacked_message_age`, `dead_letter_message_count`) through `timeSeries.list` |
| Secret Manager | `services/secrets` | gRPC + REST, global and regional secrets, versions and aliases, IAM, expiry and delayed destruction on the Emulator clock, Pub/Sub event notifications, managed rotation of Cloud SQL passwords |
| Cloud DNS | `services/dns` | Zones, record sets, changes, zone IAM policies; server policies (recorded); response policies applied to bound VPC networks; authoritative UDP/TCP server with forwarding |
| Artifact Registry | `services/ar` | Repositories API with Operations; OCI Distribution v1.1 registry with referrers; pull-through cache, remote and virtual repositories |
| Compute networking | `services/compute` | Networks, subnetworks, firewalls, routes, addresses, routers, zonal/regional/global NEGs, operations; servicenetworking; subnetworks realised as container networks; VPC peering (recorded) |
| Cloud NAT | `services/compute`, `services/nat` | Router NAT configs drive the NAT egress proxy container; drop/reject, logging, offline sink |
| Cloud SQL | `services/sql` | sqladmin v1beta4/v1 over real PostgreSQL 14–18 containers; connector (3307), IAM DB auth, authorized networks, private IP, backups (incl. the backups API and final backups on delete, and backups retained after it), point-in-time clone from archived WAL kept to `transactionLogRetentionDays` on the database clock (`groundfog time advance` does not age the WAL archive or move the Recovery window), import/export, `executeSql` (Data API) |
| GKE | `services/gke` | container v1 (gRPC + REST) over real k3s clusters; node pools, IAM-backed kube auth, Workload Identity, private nodes via NAT, NEG sync, Ingress (`gce`) and Gateway API (`gke-l7-global-external-managed`, `gke-l7-gxlb`) controllers building load balancers, real-hostname Google APIs in pods; Connect gateway (`connectgateway` v1) to each cluster's Kubernetes API; Gateway API CRDs, the Secret Manager add-on (`secrets-store-gke.csi.k8s.io`) and SecretSync from cluster settings; system metrics over OTLP; node image GC against the node pool's `diskSizeGb` and `kubeletConfig` image GC thresholds, and a free-space floor on the Runtime disk (ADR 0073) |
| Application Load Balancer | `services/lb` | Forwarding rules, proxies, URL maps, backend services/buckets, health checks, SSL certs/policies; in-process L7 proxy with frontend/backend mTLS, NEG and bucket backends, access logs; Cloud Armor policies, TCP/SSL/gRPC proxies and legacy health checks (recorded) |
| Cloud CDN | `services/cdn` | Cache modes, keys, TTLs, revalidation, negative caching, signed URLs/cookies, invalidation, LRU disk cache; `compressionMode: AUTOMATIC` serves `br` or `gzip`, preferring `br`, for GCP's compressible types between 1 KiB and 10 MiB |
| Cloud Build | `services/build` | Builds API v1 (gRPC + REST, global and regional) with Operations; steps run in order or by `waitFor` as containers sharing `/workspace`, with `script`, `allowFailure`/`allowExitCodes` and volumes; `timeout` and `queueTtl` on the Emulator clock; `build.concurrency` (default 4) Builds at once; sources from Cloud Storage (`storageSource`, as `gcloud builds submit` uploads it) or a public Git URL (`gitSource`); step logs written as they run to `log-BUILD_ID.txt` in the Build's `logsBucket`; steps run as the Build's `serviceAccount` (the Compute Engine default without one; naming one needs `iam.serviceAccounts.actAs`) and reach the Instance by real hostname through the Build agent, with the metadata server, the Instance CA trusted and an Artifact Registry proxy; substitutions (`substitutionOption`, `dynamicSubstitutions`) and `availableSecrets.secretManager`; Build triggers (global and regional) run by `triggers.run`, Pub/Sub messages (`pubsubConfig`) and webhooks (`webhookConfig`), with SCM events Recorded; worker pools Recorded |
| Certificate Manager, Network Security | `services/certs` | Certificates (self-managed and managed via the local CA), maps, trust configs, DNS authorizations; backend authentication configs, server TLS policies |

## Out of scope

Any Google Cloud product not listed above, and among others: Cloud SQL for MySQL and SQL Server
and AlloyDB; organisation, folder and Shared VPC hierarchies, VPC peering, Private Service Connect,
interconnect and VPN; classic Application Load Balancers and network (L4) load balancers other than
the in-cluster `LoadBalancer` Service allocator; GKE Enterprise and fleet features, Config Sync,
Binary Authorization, GPUs and Windows nodes; billing, quotas, budgets and SLAs; and performance
testing that depends on GCP's real latency, scale or network topology. The emulator is single-user
by design and not for production use. The
[SRS](https://github.com/groundfog-dev/groundfog/blob/main/docs/srs.md#103-out-of-scope-for-v10)
has the full list.
