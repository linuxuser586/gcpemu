---
title: GKE emulator
description: groundfog runs GKE clusters as real k3s clusters, with node pools, Autopilot, Workload Identity, private nodes, NEGs, Ingress and Gateway API load balancers, and GKE's managed observability.
---

groundfog's `gke` Service emulates the GKE API (`container` v1, gRPC and REST) over real k3s
clusters. It is a Runtime Service, so it needs a
[container runtime](/guides/running/container-runtime/); [GKE sizing](/guides/kubernetes/gke-sizing/)
says how big the Runtime machine must be.

## What works

- Node pools, IAM-backed kube auth, Workload Identity, private nodes via NAT, NEG sync
- The Ingress (`gce`) and Gateway API (`gke-l7-global-external-managed`, `gke-l7-gxlb`) controllers,
  building [load balancers](/guides/products/load-balancing/)
- Real-hostname Google APIs in pods ([Real hostnames](/guides/networking/real-hostnames/#gke-pods))
- The Connect gateway (`connectgateway` v1) to each cluster's Kubernetes API
- Gateway API CRDs, the Secret Manager add-on (`secrets-store-gke.csi.k8s.io`) and SecretSync from
  cluster settings
- System metrics over OTLP, GKE's managed collector and managed Prometheus scraping
- Node image GC against the node pool's `diskSizeGb` and `kubeletConfig` image GC thresholds, and a
  free-space floor on the Runtime disk (ADR 0073)

| Fidelity | Behaviour |
| --- | --- |
| Real | Kubernetes, container runtime, pod networking, Secrets Store CSI driver |
| Faithful | Cluster API, node pools, Autopilot node provisioning, settings and Workload restrictions, the Autopilot compatibility check, Workload Identity, NEG sync, private nodes, Gateway API CRD install, Secret Manager add-on and secret synchronization, system metrics (`monitoringConfig` `SYSTEM_COMPONENTS`) over OTLP, the managed collector, managed Prometheus scraping |
| Recorded | Machine types (except the allocatable of Autopilot nodes), autoscaling bounds, Autopilot compute classes and Spot selectors, Autopilot compatibility auditing, maintenance windows, logging config, monitoring config other than `SYSTEM_COMPONENTS` and managed Prometheus |

[Fidelity](/concepts/fidelity/) explains the levels.

## Node limit and image GC

`--gke-max-nodes` (`GROUNDFOG_GKE_MAX_NODES`, `gkeMaxNodes` in `groundfog.yaml`) sets the Node limit, the
most GKE nodes per Instance (default 5), Standard and Autopilot alike. A value that is not a whole
number of at least 1 stops `groundfog start` with an error. `groundfog status` shows the limit in force
(`info.gke.nodeLimit` in `groundfog status --json`).

`--gke-image-gc-free-space` (`GROUNDFOG_GKE_IMAGE_GC_FREE_SPACE`, `gkeImageGcFreeSpace` in `groundfog.yaml`)
sets how much free space GKE node image GC keeps on the Runtime disk, where the container runtime
keeps its volumes and images (default `10GiB`; a size such as `512MiB`, or a byte count; `0` turns
it off). Below it, unused node images are removed across every node of every cluster, oldest-used
first, until 5 GiB more than that is free; images in use, pinned, preloaded or newer than the pool's
`imageMinimumGcAge` stay, and a warning is logged when that is not enough. A boot disk's
`diskSizeGb` only caps its own node, and every node keeps its own copy of the same images on that
one disk (ADR 0073). Each node's kubelet evicts pods only below half the floor (5 GiB when it is
off), so the floor frees images first. A node takes those thresholds from the floor when it is
created and keeps them: a changed floor, or a newer emulator, reaches a node only when the node is
recreated, and `groundfog doctor` lists the nodes that differ.

On a VM runtime the floor also keeps that much free on the Backing volume, the host file system that
holds the Runtime disk as a file, which can fill while the Runtime disk shows plenty free. The
emulator finds it for Docker Desktop, Podman machine, Colima and OrbStack;
`--gke-image-gc-backing-path` (`GROUNDFOG_GKE_IMAGE_GC_BACKING_PATH`, `gkeImageGcBackingPath` in
`groundfog.yaml`) names any path on it instead, and must exist. A Containerized Instance can't read it.

## Autopilot

An Autopilot cluster starts with one node and adds one when a pod is Pending for lack of room,
removing a node once it has been empty for 30 s, never the last (FR-GKE-015). Each node
advertises the allocatable CPU, memory and 32 pods of the GKE shape its first pod fits
(`ek-standard-2` to `ek-standard-32`), whatever the host has, by reserving the rest for the
kubelet (ADR 0031); a host smaller than the shape advertises less. Pods selecting
`cloud.google.com/compute-class` or `cloud.google.com/gke-spot` get a node with those labels. At
the node limit, pods stay Pending with a `FailedScaleUp` event.

An Autopilot cluster applies GKE's Workload restrictions (FR-GKE-016) through admission webhooks
the emulator serves: privileged containers, `hostPath` (except read-only under `/var/log/`),
`hostNetwork`, `hostPID`, `hostIPC`, `hostPort` and capabilities beyond Autopilot's defaults
are refused with GKE Warden's message, `NET_ADMIN` only once `workloadPolicyConfig.allowNetAdmin`
is set. Google identities and service accounts of other namespaces cannot create or update
objects in `kube-system`; the admin kubeconfig, as the cluster's own `system:admin`, still can.
Pod requests are set as on clusters with bursting: 0.5 vCPU, 2 GiB memory and 1 GiB ephemeral
storage for each container or sidecar that sets none, at least 50m CPU and 52 MiB memory per
Pod, and memory or CPU raised to keep 1 to 6.5 GiB per vCPU. The response carries GKE's
`autopilot-default-resources-mutator` warning. These webhooks fail closed, as GKE's do.

`gcloud container clusters check-autopilot-compatibility` on a running Standard cluster puts its
pods outside `kube-system` that haven't finished through the same rules (FR-GKE-017). It returns
one issue per constraint, naming each pod's top-level workload as `<namespace>/<name>`:
`INCOMPATIBILITY` for what Autopilot refuses, `ADDITIONAL_CONFIG_REQUIRED` for `NET_ADMIN`, and
`PASSED_WITH_OPTIONAL_CONFIG` (`autogke-pod-resources`) for pods whose requests Autopilot would
change. A Standard cluster takes `--enable-autopilot-compatibility-auditing` and stores it. The
check doesn't wait for auditing to be on. Pods you put in `kube-system` yourself aren't checked,
though Autopilot would refuse them, because the check can't tell them from the cluster's own.

## Observability

A cluster whose `monitoring_config` enables `SYSTEM_COMPONENTS` exports its node, pod and
container CPU and memory usage, requests, limits, allocatable and restarts (with the last
termination reason, e.g. `OOMKilled`) over OTLP when the Instance's environment sets
`OTEL_EXPORTER_OTLP_ENDPOINT` (or `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT`), using the standard
`OTEL_EXPORTER_OTLP_*` variables and `OTEL_METRIC_EXPORT_INTERVAL` (default 60000 ms). Names follow
the OTel Collector's `kubeletstats` and `k8s_cluster` receivers (FR-GKE-014).

A cluster whose `managed_opentelemetry_config` scope is `COLLECTION_AND_INSTRUMENTATION_COMPONENTS`
serves GKE's managed collector: pods send OTLP logs, metrics and traces to
`opentelemetry-collector.gke-managed-otel.svc.cluster.local`, on 4317 (gRPC) or 4318 (HTTP,
protobuf or JSON), as on GKE. No collector pods run: the Service is an `ExternalName` for the
node's own `metadata.google.internal`, where the node relays OTLP to the Instance (ADR 0034).
The Instance adds the cluster, namespace, pod, container (for a single-container pod), node and
owning workload that the sender didn't set, of the pod named by the resource's `k8s.pod.uid`
(in any phase), or else of the pod at the sender's address, so a `hostNetwork` pod is attributed
only by its `k8s.pod.uid`. It then forwards each signal to the same OTLP endpoint as the system
metrics. A signal's own `OTEL_EXPORTER_OTLP_{LOGS,METRICS,TRACES}_*` variables win
over the general ones. The variables are read on each export. With no endpoint set, or a
protocol other than `grpc` or `http/protobuf` (logged once), exports succeed and the data is
dropped. A failed forward fails the pod's export, which the sender
retries. The scope also installs the `instrumentations.telemetry.googleapis.com` CRD. Setting
the scope to `NONE` removes the Service and keeps the CRD, the namespace and your objects
(FR-GKE-019).

With Managed Prometheus enabled (the default on Autopilot), a cluster has GMP's `PodMonitoring`
and `ClusterPodMonitoring` CRDs. With the same OTLP endpoint set, the Instance scrapes the pod
endpoints they select through the API server, at each endpoint's `interval` and `timeout`
(ADR 0038). It applies `metricRelabeling`, seeing a histogram or summary as one series under its
family's name, and exports metrics named as the OTel Collector's `prometheus` receiver names them
by default, with the attributes above, `service.name` (the PodMonitoring's or
ClusterPodMonitoring's name) and `service.instance.id` (`<pod>:<port>`) (FR-GKE-020). Endpoints'
`authorization`, `basicAuth`, `oauth2`, `tls` and `proxyUrl`, and `limits`, are not applied; the
object's `ConfigurationCreateSuccess` condition names any that are set. Disabling Managed
Prometheus stops the scraping and keeps the CRDs and your objects.

While the Managed OpenTelemetry scope is on, an `Instrumentation` object
(`telemetry.googleapis.com/v1alpha1`) with `autoInstrumentationConfig.configInjection.enabled:
true` sets GKE's OTel SDK variables in the containers and native sidecars of new pods its
`selector` picks in its namespace:
`OTEL_EXPORTER_OTLP_ENDPOINT` (the managed collector's port 4318), `OTEL_TRACES_SAMPLER` and
`_ARG`, `OTEL_METRIC_EXPORT_INTERVAL`, and `OTEL_{TRACES,METRICS,LOGS}_EXPORTER` (`none` for a
provider set to `null` in `otelSDKConfig`). It also sets the generative AI upload variables
when `promptsResponses.uploadBasePath` is set, and `k8s.pod.uid` for `hostNetwork` pods. When
several objects select a pod, the most recently updated one applies. GKE's values replace a
pod's own variables of the same name, except that a `hostNetwork` pod's own
`OTEL_RESOURCE_ATTRIBUTES` are kept after `k8s.pod.uid`. Existing pods are unchanged until they
are recreated (FR-GKE-021).

## LoadBalancer Services

`LoadBalancer` Services are given node addresses on the cluster's VPC by k3s's built-in service
load balancer (servicelb), the emulator's in-cluster L4 allocator (FR-GKE-009). On a VM runtime,
or when the cluster's subnetwork is a Translated network, the host can't reach node addresses,
so the emulator serves them instead: on a loopback address, reported as the Service's ingress
and by `groundfog env` as `GROUNDFOG_GKE_<CLUSTER>_<NAMESPACE>_<SERVICE>_<PORT>`, and relayed to the
Service's node port. Only TCP ports are served. When the emulator itself runs in a container, see
[Container image](/guides/running/container-image/#on-a-vm-runtime).

## More

- [Deploy to a local GKE cluster](/guides/jobs/gke/)
- [Kubernetes Services from the host](/guides/kubernetes/services-from-the-host/)
- [A cluster's DNS endpoint](/guides/kubernetes/cluster-dns-endpoint/)
- [VPC workloads reaching the host](/guides/networking/vpc-workloads-reaching-the-host/)
