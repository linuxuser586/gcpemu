---
title: 'Real hostnames: GKE pods and Host mode'
description: Clients that call storage.googleapis.com and friends by their real names reach the emulator, from GKE pods automatically and from the host in Host mode.
sidebar:
  order: 3
---

The emulator includes a Google front end (Service endpoint `frontend`, a dynamic port unless you
pass `--port frontend=N`). It terminates TLS for the real hostnames the API gateway serves
(`storage.googleapis.com`, `pubsub.googleapis.com`, `sqladmin.googleapis.com`,
`iamcredentials.googleapis.com`, `oauth2.googleapis.com`, …) and for every
`LOCATION-docker.pkg.dev`. Certificates come from the instance CA (`<data-dir>/ca.pem`). It then
passes HTTP/1.1, HTTP/2 and gRPC through to the emulator unchanged. APIs the emulator doesn't
serve (`logging.googleapis.com`, …) are never redirected.

## GKE pods

**GKE pods** use real hostnames automatically. Each node answers DNS for the served names with
169.254.169.254 and relays port 443 there to the Google front end. A mutating admission webhook mounts a
bundle of the host's Public roots plus the Instance CA at `/etc/ssl/certs/ca-certificates.crt`
and `/etc/groundfog/certs/`. It also sets `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`,
`NODE_EXTRA_CA_CERTS` and `GCE_METADATA_HOST`. Unmodified Go, Python, Java and Node clients get
Workload Identity tokens from the metadata server and reach the emulated Services without any
Endpoint override. To opt a namespace or a pod out, label it `groundfog.dev/inject=disabled`;
`kube-system` is always skipped. Nodes also trust the CA in their own system store.

Under `--iam-mode enforce`, pods and Build steps must sign in, as on GCP: with Workload
Identity, with a node or Build service account through the metadata server, or with a key. A
pod's request without credentials, or with the `owner` token, is refused with 401
`CREDENTIALS_MISSING` on the API gateway and a Bearer challenge on the registry. A Cloud Storage
V4 signed URL is credentials: the signature alone decides, by the signer's permissions, and the
Request log names the signer. Under `audit`
it is still the Default principal, and the Instance logs that `enforce` would refuse it. The
Workload front-end relays and registry proxies of GKE nodes and the Build agent reach Service
endpoints of their own, `frontend-workload` and `ar-workload`, which mark their requests as a
Workload caller's. Host
clients, Host mode and the Registry relay keep the Default principal (ADR 0092).

GKE nodes pull every image through the emulator's registry, as their node pool's service account,
and never fall back to the image's own registry (ADR 0095). Public images on other registries come
through Artifact Registry's anonymous pull-through cache. A private image on another registry, such
as `ghcr.io` with an `imagePullSecret`, can't be pulled: push it to an emulated Artifact Registry
repository instead. A Docker Hub rate limit on the cache fails the pull until it lifts. Only the
node's own pulls use the node service account: a pod's own requests to the node's registry proxy
on port 5000 carry the pod's credentials, if any.

### Pods that need real Google

Containers that a pod starts itself, such as the ones BuildKit runs for a Dockerfile's `RUN`
lines, get the cluster's DNS but not the CA, so `storage.googleapis.com` fails TLS in them.
`go mod download` fails this way, because proxy.golang.org redirects every download to a bucket
there. Label the pod that starts them `groundfog.dev/googleapis=real`. The webhook then points the
pod's DNS, which its containers inherit, at a resolver on the node that resolves
`*.googleapis.com` through Cloud DNS to real Google, as on GCP. Every other name, including
`LOCATION-docker.pkg.dev`, still resolves through the cluster. The pod's calls to every
`googleapis.com` API are then deliberately Escaped requests, so the label suits public data and
anonymous calls only; on private nodes they need Cloud NAT. A pod that sets `dnsPolicy: None`
keeps its own DNS, and a `dnsConfig` of its own is merged in. The label does nothing in
`kube-system` or with `groundfog.dev/inject=disabled` (ADR 0019).

The pod's own containers do trust the CA, so one that reads a bucket the Instance doesn't have,
such as a public one on real Cloud Storage, gets 404 `NoSuchBucket` from the Google front end
instead. Playwright's browser download fails this way, since `cdn.playwright.dev` redirects to the
`chrome-for-testing-public` bucket, and so does the Go module proxy, which redirects to
`proxy-golang-org-prod`. The fix is the same `groundfog.dev/googleapis=real` label on that pod. Its
`googleapis.com` calls are then Escaped requests, as above, so it loses the emulated
`googleapis.com` Services and the Instance's Workload Identity tokens. A workload that needs both
public buckets and the emulated Services should download in a separate labelled pod, or at image
build time. A pod doesn't get a Read-through: that applies only to clients of `--gfe-bind`
(ADR 0019, ADR 0021).

```yaml
metadata:
  labels:
    groundfog.dev/googleapis: real   # e.g. on the BuildKit pod or a Playwright download pod
```

## Host mode

**Host mode** (`groundfog start --host-mode`, Linux hosts only: `start` refuses it on macOS and Windows,
in a Containerized Instance on a VM runtime, and on a Linux host whose runtime is a VM runtime, such as Docker Desktop,
where the VM relay is on) does the
same for host processes without root. It starts a labelled container (`groundfog-<id>-hostmode`) that the host reaches at its
container IP. The container serves HTTPS on :443, plain HTTP on :80 and DNS on :53, answering the
served names with its own IP. It forwards other `googleapis.com`/`pkg.dev` names to your real
upstream resolvers and everything else to the emulated Cloud DNS. `groundfog env` prints the IP as
`GROUNDFOG_HOST_MODE_IP` and writes setup steps to stderr. There are two ways to send the names
there:

```sh
# per-domain DNS routing with systemd-resolved (lasts until the bridge restarts)
sudo resolvectl dns <bridge-if> <ip> && sudo resolvectl domain <bridge-if> ~googleapis.com ~pkg.dev
# or a static /etc/hosts block (remove it when done)
groundfog hosts | sudo tee -a /etc/hosts
```

## Trusting the Instance CA

Then trust the CA with `groundfog ca install`. On Linux and macOS it goes in the system trust store;
on Linux it also goes in Docker's and containerd's per-registry trust for every
`LOCATION-docker.pkg.dev`, and, with `certutil` (`libnss3-tools`), in the browser NSS databases:
Chrome's `~/.pki/nssdb`, the Chromium snap's and the flatpak Chromium's and Chrome's own databases
(each only once the browser has run), and every native, snap and flatpak Firefox profile.
containerd's trust is a `/etc/containerd/certs.d/HOST/hosts.toml` file. A kubelet on the host pulls through containerd's
CRI, which reads it only when CRI's `config_path` includes that folder, which by default is so only
from containerd 2.2. Otherwise `ca install` and `groundfog doctor` print the `config.toml` change to
make, followed by `sudo systemctl restart containerd`. Emulated GKE clusters are not affected:
their nodes pull with their own registry settings. Colima and Podman
machine keep their own registry trust inside their VM, so for them `ca install` prints the
command to run there; Docker Desktop and OrbStack use the macOS keychain. Docker Desktop reads
it only when it starts, so `ca install` and `ca uninstall` tell you to restart it.

On Windows it
adds the CA to the current user's ROOT certificate store with `certutil -user -addstore Root`,
which needs no administrator rights. Windows shows a security dialog to confirm the change, and
another for `groundfog ca uninstall`; choose Yes. The macOS System keychain and the Windows Root store
keep every CA added to them, so `ca install` first removes the Instance's earlier CAs there (those
named `groundfog local CA (<instance>)` left by a wiped data directory or a rotation), each with its
own Windows dialog, and `ca uninstall` removes them all; another Instance's CA is never touched.
Windows' `curl.exe` (Schannel) also checks revocation: every certificate the Instance CA issues names an empty CRL that the API gateway
serves at `http://<--bind address, or 127.0.0.1>:<gateway port>/ca.crl` (ADR 0046). The CRL is
served only on the Instance's own host, so curl on another Windows machine reaching the Instance
through `--gfe-bind` still needs `--ssl-revoke-best-effort`. The URL names the port the gateway
listens on, so on a Windows host publish a Containerized Instance's gateway on the same port
(`-p 4443:4443`).

`groundfog ca rotate` replaces the CA in the browser NSS
databases, and `groundfog doctor` reports where it is trusted: the OS store, the browser NSS databases,
and Docker's and containerd's registry trust; for a VM runtime it notes that it cannot check and
repeats `ca install`'s advice. `ca install --cert FILE` and
`ca uninstall --cert FILE` (`-` for stdin) do the same for another CA certificate, such as a
Containerized Instance's (see
[Trusting the CA on the host](/guides/running/container-image/#trusting-the-ca-on-the-host)). The
Web console's Certificate Manager view rotates a running Instance's CA too (Rotate CA), but changes
no Host trust: run `groundfog ca install` afterwards.

### Per shell, without installing it

Or trust it per shell with
`eval "$(groundfog env --trust)"`. That sets `SSL_CERT_FILE` to `<data-dir>/ca-bundle.pem`, which
holds the host's Public roots plus the Instance CA. The Public roots are the root CAs the host
trusts for public sites: its system bundle file on Linux, the roots the keychain trusts on macOS
(system roots, plus those an admin or user trusted, minus those they denied), and the ROOT
certificate store on Windows. They never include another Instance's CA, even one `ca install` put
in the host's trust store. On macOS, Apple's date-limited distrusts (such as Entrust's) don't carry
over to the bundle; if the keychain can't be read, `/etc/ssl/cert.pem` is used and `groundfog doctor`
warns. An Instance reads them when it starts. `groundfog env` always exports `GROUNDFOG_CA_FILE`. To test without changing the host, use `curl
--resolve storage.googleapis.com:443:<ip> --cacert "$GROUNDFOG_CA_FILE" …`, or give Go clients a
`net.Resolver` that dials `<ip>:53`.
