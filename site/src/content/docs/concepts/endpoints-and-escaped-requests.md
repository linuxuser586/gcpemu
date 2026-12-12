---
title: Endpoints and Escaped requests
description: How clients reach an Instance through Endpoint overrides or Host mode, and how the invalid universe keeps a misconfigured client from reaching Google.
sidebar:
  order: 3
---

## Control plane and data plane

The **Control plane** is the APIs that create, read, update and delete resources. The **Data
plane** is the traffic those resources carry: object bytes, load-balanced requests, Postgres
connections, DNS queries. groundfog serves both.

## Service endpoints and the API gateway

A **Service endpoint** is a named address at which an Instance serves clients: a Service's own
port, the **API gateway**, which receives every Control plane request and routes it to its
Service, or a forwarding rule's host listener. `groundfog env` prints them, and
`<data-dir>/endpoints.json` lists them ([Service endpoints](/reference/service-endpoints/)).

## Two ways to reach an Instance

- **Endpoint overrides**: client-side configuration, such as an environment variable, an
  OpenTofu provider setting or an SDK option, that points a client at a Service endpoint instead
  of at Google. `groundfog env` and `groundfog tofu-provider` write them.
- **Host mode**: the Instance answers on Google's real hostnames, through local DNS and the
  Instance CA, so clients need no override at all
  ([Real hostnames](/guides/networking/real-hostnames/)).

## Escaped requests

An **Escaped request** is one a client configured for an Instance still sends to real Google,
because no Endpoint override or Host mode covers it. To make those fail loudly instead,
`groundfog env` gives clients the **invalid universe**, the universe domain `groundfog.invalid`:
an API with no Endpoint override goes to `<api>.groundfog.invalid`, which never resolves.

**Foreign credentials**, credentials no Instance issued, such as a key or an application-default
login from real Google, send their token requests to Google even when every API has an override.
[gcloud and the client libraries](/guides/networking/gcloud-and-client-libraries/#foreign-credentials)
shows how to keep them out.

The acceptance suites run the real clients behind an **Escape guard**, a proxy that refuses every
request that would leave the machine, so an Escaped request fails the test that made it
([Acceptance suites](/project/acceptance-suites/)).
