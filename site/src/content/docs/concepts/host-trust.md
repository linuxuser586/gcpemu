---
title: The Instance CA and Host trust
description: The certificate authority each Instance creates, where the host trusts it, and how pods, build steps and shells are given it.
sidebar:
  order: 4
---

## Instance CA

Each Instance creates a root certificate authority, the **Instance CA**, the first time it starts.
It signs Google-managed certificates (Certificate Manager and load balancers) and the certificates
Host mode serves on Google's hostnames. An Instance keeps its CA until you rotate it; rotating
re-issues the Google-managed certificates from the new CA and leaves self-managed certificates as
they are.

## Host trust

**Host trust** is the places on your machine that trust the Instance CA: the OS certificate store,
container runtimes' registry trust and browsers' certificate databases. `groundfog ca install`
adds it to them, and `groundfog doctor` reports where it is
([Real hostnames](/guides/networking/real-hostnames/#trusting-the-instance-ca)).

Without installing it, `groundfog env` always exports `GROUNDFOG_CA_FILE`, and `groundfog env
--trust` sets `SSL_CERT_FILE` to a bundle of the host's **Public roots** plus the Instance CA, so
HTTPS clients in that shell trust the Instance ([Point clients at an Instance](/get-started/env/)).

## Workloads

GKE pods and Cloud Build steps get the Public roots plus the Instance CA without any setup, so they
reach the Instance by Google's hostnames, as they would reach Google on GCP. They never get
another Instance's CA: Instances come to trust each other only by Pairing
([Linked Instances](/guides/networking/linked-instances/)).
