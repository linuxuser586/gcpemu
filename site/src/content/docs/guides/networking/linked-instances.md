---
title: Linked Instances
description: Pair two Instances, share Projects from a long-lived office Instance, and delegate them from a laptop's.
sidebar:
  order: 2
---

A team can share one long-lived Instance on an office machine while each member keeps their own on a
laptop. Two Instances first pair, after which each accepts the other over a link
([ADR 0027](https://github.com/groundfog-dev/groundfog/blob/main/docs/adr/0027-instances-delegate-whole-projects-to-paired-instances.md)).
Pairing is approved on both sides, because it gives the other machine the authority to assert Principals.

## Pairing

The Instance that accepts Pairing requests, the office one here, passes `--link-bind <address>`
(repeatable; `linkBind` / `GROUNDFOG_LINK_BIND`). It then serves the link protocol on
`<address>:4511` (`--port link=N` for another port) over mutual TLS: each side presents a
certificate from its own Instance CA. Nothing else is served there, and every request but a
Pairing request needs a Pairing, so `--link-bind` needs no `--i-understand-this-is-insecure`.
`groundfog status` lists the addresses as `link`.

```sh
# on the laptop: shows the office Instance's name, Instance ID and CA fingerprint, and asks to go on
groundfog link pair 192.168.1.20
# on the office machine: shows the laptop's request, with its own fingerprint, and asks to approve it
groundfog link requests
groundfog link approve            # or: groundfog link approve <request> / groundfog link reject <request>
```

`link pair` waits up to 5 minutes for the approval; an Instance keeps at most 16 Pairing requests
waiting, and refuses more until one is decided. A newer request from the same Instance replaces its
older one, which is refused as superseded. Compare the fingerprints with the other
machine's owner before approving; `--yes` skips the questions, for scripts. Once approved, each side
pins the other's Instance CA, and names the link after the other Instance (`--name` for another
name, which is needed when two links would share one). The Admin API serves the same steps under
`/_emu/v1/links`, for the Web console.

- `groundfog link list` lists the links. `groundfog link unpair <name>` removes one; that side stops
  accepting the other at once. Unpair it on the other side too.
- An Instance that is not paired, or whose Instance CA no longer matches the one pinned, is refused,
  and the error says which. `groundfog ca rotate` therefore breaks an Instance's links, and both sides
  report it, naming the link. A side calls a link broken only on what it saw itself: its own CA was
  rotated, or dialling the other Instance found another CA, which `link list` keeps showing, across
  restarts, until a dial finds the pinned CA again. A refused connection that only claims to be the
  other Instance, with another CA, is a warning on the link instead, since anyone could claim it; on
  a link the other side only connects in on, that warning is all this side can see of a rotation.
  Pairing again replaces the old link; the request then warns which link it replaces, so that a
  stranger claiming that Instance's ID is not approved by mistake.
- If `link pair` loses its connection just as the other side approves, only the other side keeps
  the link. Run `groundfog link pair` again: the other side answers at once, since it is already
  paired.
- Instances negotiate a link protocol version. One with no version in common is refused, at Pairing
  and on connect, with an error naming both versions. This release speaks version 2, which added
  the Load balancing frontends of Delegated Projects, so an Instance from before it must be upgraded
  too.
- Links are configuration, kept in `<data-dir>/links.json`: Reset and State snapshots leave them
  alone, and a Persistent Instance keeps them across restarts. An Ephemeral Instance keeps them in
  memory.
- `groundfog doctor` reports each link: its state, whether the other Instance answers, and at which
  protocol version. A link whose other side has no `--link-bind` is inbound only.

## Discovering Instances on the LAN

An Instance with `--link-bind` advertises itself over mDNS/DNS-SD as `_groundfog._tcp` on the
interfaces holding those addresses, with its Instance name, Instance ID, link protocol version and
CA fingerprint in TXT records. An Instance without `--link-bind` never advertises. On the laptop:

```sh
groundfog link discover           # NAME is <Instance name>@<host>, e.g. office@desk; --json for scripts
groundfog link pair office@desk   # or by Instance name, when only one Discovered Instance has it
```

`link discover` lists the Discovered Instances, marking those already paired and those that cannot
be paired as they are, such as one with no link protocol version in common. Two Instances with the
same Instance name on one host share a name, and only one is listed; pair the other by address.
Discovery pairs nothing: `link pair` by name still shows the other Instance's identity, refuses one
whose CA is not the one it advertised, and waits for the other side's approval. The Admin API serves the same list
at `GET /_emu/v1/links/discovered`.

Multicast usually doesn't cross container networks' bridges or CI runners' networks. List the link
addresses there with `--link-discover <host[:port]>` (repeatable; `linkDiscover` /
`GROUNDFOG_LINK_DISCOVER`): `link discover` asks each who it is and lists it too, or says why it cannot.

mDNS shares port 5353 with the `dns` Service's default port and with the OS's mDNS daemon
(avahi-daemon, mDNSResponder, Windows' DNS Client). Advertising binds the mDNS group address with
`SO_REUSEADDR`/`SO_REUSEPORT` (the wildcard on Windows), so it never receives the unicast queries
Host mode's DNS forwarding sends the `dns` Service; browsing queries from an ephemeral port and binds
nothing on 5353. If the Instance cannot advertise, it logs why and is still paired by address.

On macOS, Local Network privacy refuses multicast to a process the user hasn't allowed: the first
`link discover` or `start --link-bind` may ask, and a refusal shows as "no route to host". Allow the
app running groundfog, such as the terminal, under System Settings > Privacy & Security > Local Network.

## Shared and Delegated Projects

Once paired, the office Instance shares Projects and the laptop delegates them. From then on the
laptop forwards every request naming a Delegated Project over the link, REST and gRPC, whatever
the Service, so `gcloud`, OpenTofu and SDK clients configured against the laptop work on the
office's Projects too:

```sh
# on the office machine: share with every paired Instance, including later ones, or with one: --with laptop
groundfog link share team-shared
# on the laptop: the link must share it, and the laptop must not have a Project of that name
groundfog link delegate team-shared --to office
```

- The laptop authenticates the caller, at its own IAM enforcement level, and asserts their
  Principal over the link; a caller with no credentials is the laptop's Default principal. The
  office checks IAM at its own level, as that Principal. A PERMISSION_DENIED from the office names
  the Principal the laptop asserted.
- A request names a Project by `projects/P` (an ID or number) in its REST path or in a gRPC request
  message's resource names (gzip-compressed or not), or, for the bucket collection
  (`gcloud storage buckets list`), by its `project` parameter, or for an XML API bucket by its
  `x-goog-project-id`. A request naming Projects that are not all delegated to one link, such as
  a local subscription to a delegated topic, fails with FAILED_PRECONDITION, since no one Instance
  holds both.
- Requests that name no Project are routed by what owns them:
  - **Buckets.** The office tells the laptop which buckets its Shared Projects own, and keeps that
    list current. A request on a bucket the laptop doesn't have goes to the office if the bucket is
    in a Delegated Project. That covers the JSON API, uploads (resumable ones included), downloads,
    the XML API and signed URLs, but not batches, which the laptop always serves. The laptop learns
    the list when it connects to the office, and `groundfog link delegate` fetches it before it
    returns. Bucket names are global across the link: creating a bucket whose name the other side
    already holds fails with 409. Only the laptop checks this, and only against buckets in Projects
    shared with it, so the office can still create a name the laptop holds, and the laptop's own
    bucket then wins for requests through the laptop.
  - **Service accounts.** A service account under `projects/-` (`generateAccessToken`, `signBlob`,
    key creation) and the token endpoint's JWT-bearer grant are routed by the Project in the
    account's email. When a caller presents an access token the office issued, for a service
    account of a Project it shares with the laptop, the laptop asks the office whose it is and
    asserts that service account.
  - **Merged lists.** Resource Manager's Project lists (`gcloud projects list`) and REST lists under
    `projects/-` go to the laptop and to every link it delegates to. Each office answers with the
    items of the Projects it shares, the laptop keeps those it delegates, and it pages through the
    answers as one list, one Instance after another. If any office is unreachable, the whole list
    fails with UNAVAILABLE. gRPC lists, and Resource Manager's v3 `projects.list` by parent, which
    the emulator does not serve, are not merged.
- The office serves a forwarded request only if every Project it names is shared with that link,
  and never serves its Admin API or Web console over a link.
- Over a link, the office reports the Data plane addresses of its LAN listeners, which the
  laptop's machine can reach, rather than its loopback addresses: the `--link-bind` address the
  request came in on when a listener serves it, otherwise the first one. Clients then connect to the
  office directly, with the same credential checks as any LAN client. A GKE cluster's `endpoint` names its
  `--gke-bind` address, so `gcloud container clusters get-credentials` through the laptop writes
  a kubeconfig for the office. Without `--gke-bind`, the endpoint is empty and the cluster's `statusMessage` names the flag. Artifact Registry's `registryUri` and
  image URIs put the `--ar-bind` address in front of the pkg.dev name
  (`<address>:<port>/us-central1-docker.pkg.dev/<project>/<repository>`), which pulls and pushes
  as is; without `--ar-bind`, they keep the pkg.dev name. Cloud SQL reports the `--sql-bind`
  address, or no address without it, and then refuses the connectors' settings with a message
  naming `--sql-bind`. A key created through a real Google hostname names
  Google's endpoints (ADR 0021). A forwarding rule keeps its Declared address for every
  caller (ADR 0027), and a LoadBalancer Service's ingress lists the office's `--lb-bind`
  addresses it serves after its own. A client reaching the office through `--gfe-bind`, or at a
  `--bind` address beyond loopback, is told the same `--gke-bind` and `--sql-bind` addresses.
- The laptop's `groundfog env` names the office's Load balancing frontends for its Delegated
  Projects, forwarding rules and LoadBalancer Services, at the `--lb-bind` address the office tells
  the laptop (the one on the `--link-bind` address it asked on, else the first) and the rule's or
  Service's port: `GROUNDFOG_LB_<PROJECT>_<REGION|GLOBAL>_<NAME>` and `GROUNDFOG_GKE_*` as usual. The
  usual names apply across both Instances together: `GROUNDFOG_LB_<NAME>` is printed only while the
  name is unique on both, and a variable both would print, such as `GROUNDFOG_GKE_*` for a cluster
  name each has, is withheld. A Load balancing frontend with no `--lb-bind` address on the office
  (no `--lb-bind`, or another Load balancing frontend holds the address) gets no variable, never a loopback or
  Declared address, and `groundfog env` says why on stderr, as it does when the office is
  unreachable, so `eval "$(groundfog env)"` keeps working. While the office is unreachable, no
  `GROUNDFOG_LB_<NAME>` is printed at all, since the office's rules might share the name; the
  qualified variables and the laptop's `GROUNDFOG_GKE_*` stay, and stderr warns that one of those may
  collide with an office Service. `groundfog status` lists them under
  `linked load balancing frontends`, by link (Admin API: `GET /_emu/v1/links/lb-frontends`). Only
  Projects delegated to the laptop are listed.
- The laptop holds no state for a Delegated Project: a reference to it never creates it there,
  and under `--strict-projects` it counts as existing, since its requests are forwarded. Anything
  that would still create state for it on the laptop, such as a request naming it only in its
  body, or a seed, fails with FAILED_PRECONDITION naming the link. A Project the laptop already
  has, or shares, cannot be delegated, so local state is never shadowed or merged.
- While the office is unreachable, requests for its Delegated Projects fail with UNAVAILABLE,
  naming the link; the laptop stays ready.
- The laptop's Reset and State snapshots act on its local Projects only, and the Delegated
  Projects' resources stay on the office. Shares and Delegations are configuration in `links.json`,
  like the links: they survive Reset. Unpairing a link drops the Shares with it and the Delegations
  to it.
- The laptop's Request log records each forwarded request, marked with the link it went over
  (`delegated` in the Admin API), and its fault rules still match it. Forwarded requests do not
  move the laptop's deterministic clock.
- `groundfog link unshare <project>` (or `--with <link>`) and `groundfog link undelegate <project>` undo
  them, and `groundfog link list` lists the Shared and Delegated Projects. A Project unshared while
  still delegated fails with PERMISSION_DENIED until the laptop undelegates it. An Instance never
  delegates a Project it shares, nor shares one it delegates. The Admin API serves them under
  `/_emu/v1/links/shares` and `/_emu/v1/links/delegations`.
