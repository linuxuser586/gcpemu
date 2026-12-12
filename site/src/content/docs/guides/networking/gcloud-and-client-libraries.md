---
title: gcloud and the client libraries
description: Point gcloud, registry clients and the Go, Python, Node and Java client libraries at an Instance, and keep them from reaching Google.
sidebar:
  order: 4
---

## gcloud

Pointing gcloud at an instance needs nothing beyond `eval "$(groundfog env)"` plus a token: for
example `echo owner > /tmp/tok; export CLOUDSDK_AUTH_ACCESS_TOKEN_FILE=/tmp/tok`.

`groundfog env` also sets `CLOUDSDK_CORE_UNIVERSE_DOMAIN=groundfog.invalid`, in Host mode too. A gcloud
API with no `CLOUDSDK_API_ENDPOINT_OVERRIDES_<API>` then goes to `<api>.groundfog.invalid`, which
never resolves, so the command fails instead of reaching Google. gcloud also refuses credentials
stored for Google (`gcloud auth login`, or a key from real Google) with a universe mismatch
error, so they are never sent to the instance; use the token file above, or a key the emulator
issued. Outside Google's universe gcloud behaves differently in a few places:

- `gcloud compute images list` and `gcloud compute instances create` without `--image*` flags fail
  looking up the universe descriptor at `storage.groundfog.invalid`. Pass `--no-standard-images`, or
  `--image-family` with `--image-project`.
- `gcloud storage buckets create` requires `--location`.
- `gcloud storage sign-url` needs `--path-style-url`, and a key the emulator issued
  (`--private-key-file`). It signs for the XML API at `CLOUDSDK_STORAGE_GS_XML_ENDPOINT_URL`,
  which `groundfog env` sets to the API gateway. Without the flag it puts the bucket name in front of
  the gateway's IP address.

`groundfog env --no-universe` leaves that variable out, for a shell that also points gcloud at Google
with stored credentials.

`gcloud builds submit` can't stream the build log outside Host mode; see
[Cloud Build](/guides/products/cloud-build/#gcloud-builds-submit).

## Registry clients

Registry clients log in to `$GROUNDFOG_REGISTRY` as `oauth2accesstoken` with `gcloud auth print-access-token`.
They need not log in at all: on that loopback address a request without credentials, or with the
`owner` token, is the Default principal at every IAM enforcement level, `enforce` included, as on
the API gateway, so `crane`, `oras`, `trivy`, `helm` and `docker` work as they are. Credentials that
are sent but fail, an Authorization header in a scheme other than Basic or Bearer included, are
refused under `enforce`. The `--ar-bind` and `--gfe-bind` listeners still
need credentials, and so, under `enforce`, do GKE pods and Build steps (ADR 0092).
That address works for a VM runtime's own `docker push` too, through the Registry relay (see
[Container runtime](/guides/running/container-runtime/#pushing-images-on-a-vm-runtime)), or on a
Containerized Instance through its Published registry port (see
[Container image](/guides/running/container-image/)).

## Client libraries

For the client libraries, `groundfog env` sets `GOOGLE_CLOUD_UNIVERSE_DOMAIN=groundfog.invalid` (which
`--no-universe` keeps). A Go client, or a generated gRPC client such as Pub/Sub in Python or Node,
then sends an API with no endpoint override to `<api>.groundfog.invalid` instead of Google. The Python
and Node Cloud Storage clients ignore the variable, so they need the Cloud Storage port that
`STORAGE_EMULATOR_HOST` names, with a scheme, which `groundfog env` leaves out:

- Python: `STORAGE_EMULATOR_HOST=http://$STORAGE_EMULATOR_HOST`.
- Node: `new Storage({apiEndpoint: 'http://' + host})`, with `STORAGE_EMULATOR_HOST` unset before
  the client is made. The Node client sends JSON API calls to the variable as it is, without
  `/storage/v1`, so no value of it works.

The Java Cloud Storage client ignores `STORAGE_EMULATOR_HOST`. From google-cloud-storage 2.80.0
(`libraries-bom` 26.95.0) it follows the variable and goes to the unresolvable
`storage.groundfog.invalid`; before that it ignores the variable too and goes to
`storage.googleapis.com`. Either way, pass the emulator host yourself:
`StorageOptions.newBuilder().setHost("http://" + System.getenv("STORAGE_EMULATOR_HOST"))`. Its ADC
(the metadata server, or the key `groundfog env` names) is in the Invalid universe, so it needs no
other change.

`groundfog env` also sets `GOOGLE_API_USE_MTLS_ENDPOINT=never`, which `--no-universe` keeps. In
`always` mode, or when a client certificate is found, a Go client dials a hard-coded
`<api>.mtls.googleapis.com`, which the universe does not change. If you set
`GOOGLE_API_USE_MTLS_ENDPOINT=always` after `eval "$(groundfog env)"`, a Go client for an API with no
endpoint override reaches Google. The Python client libraries refuse mTLS outside Google's
universe, so they fail instead. The Node client libraries build the mTLS host from the universe,
so in `always` mode they stay on the unresolvable `<api>.groundfog.invalid`, and with
`GOOGLE_API_USE_CLIENT_CERTIFICATE=true` they refuse mTLS outside Google's universe.

## Emulator keys

Service-account keys the emulator issues say `"universe_domain": "groundfog.invalid"`. A Go client
that loads one needs `GOOGLE_CLOUD_UNIVERSE_DOMAIN=groundfog.invalid`, even outside a `groundfog env`
shell; without it the first request fails with a universe mismatch. With it, Go clients sign their
own JWTs from the key instead of calling its `token_uri`, which the instance also accepts. Some
clients compare the key with Google's universe whatever the variable says:

- Python Cloud Storage with credentials passed explicitly: pass
  `client_options={"universe_domain": "groundfog.invalid"}`.
- Node Pub/Sub before google-gax 6.18.0, including with `PUBSUB_EMULATOR_HOST`: pass
  `universeDomain: 'groundfog.invalid'` with `emulatorMode: true`, since any `universeDomain`
  otherwise turns emulator mode off. From 6.18.0 it compares the key with
  `GOOGLE_CLOUD_UNIVERSE_DOMAIN`, and with `PUBSUB_EMULATOR_HOST` not at all, so it needs no change.
- Java Pub/Sub on the plaintext `PUBSUB_EMULATOR_HOST` channel the emulator docs describe:
  grpc-java sends no credentials over plaintext, and gax compares `NoCredentialsProvider` with
  Google's universe. Next to `setCredentialsProvider(NoCredentialsProvider.create())`, call
  `setUniverseDomain("googleapis.com")` on each settings builder, `Publisher` and `Subscriber`.
- An OpenTofu `provider "google"` block that loads a key: set `universe_domain = "groundfog.invalid"`,
  as the `groundfog tofu-provider` blocks do.

## The metadata server

The metadata server that `groundfog env` points host processes at is in the Invalid universe too.
Python google-auth otherwise looks up each account's Regional Access Boundary at
`iamcredentials.googleapis.com`, which no Endpoint override covers (ADR 0009). ADC through it
needs nothing else, except that Python Cloud Storage with those credentials passed explicitly
needs the same `client_options` as an emulator key. In GKE pods the metadata server stays in
Google's universe, and the instance answers the lookup. On a machine where someone ran
`gcloud auth application-default login`, ADC uses a key instead, as below.

## Foreign credentials

Credentials the instance did not issue, such as a key from real Google or gcloud's
application-default login, send their token requests to `oauth2.googleapis.com`. Go HTTP clients,
Python Cloud Storage with credentials passed explicitly and the Node REST fallback fetch a token
before they check the universe, so that request reaches Google even when every API has an
endpoint override. ADC finds gcloud's `application_default_credentials.json` before the metadata
server, so when it exists and `GOOGLE_APPLICATION_CREDENTIALS` is unset, `groundfog env` exports
`GOOGLE_APPLICATION_CREDENTIALS` pointing at an emulator key for the metadata server's service
account (ADR 0010). It never overrides a `GOOGLE_APPLICATION_CREDENTIALS` you set, but it warns,
as `groundfog doctor` does, when that file is not in the Invalid universe. In host mode those token
requests reach the instance instead, which refuses a refresh token Google issued (one starting
`1//`, or sent with gcloud's application-default client ID) with 400 `invalid_grant` rather than
taking it as the default Principal.

## The Cloud SQL Auth Proxy

The Cloud SQL Auth Proxy v2 puts a static `--token` in Google's universe, so in a `groundfog env`
shell it refuses the token with a universe mismatch. Its `--universe-domain` cannot go with
`--sqladmin-api-endpoint`, so run it with `GOOGLE_CLOUD_UNIVERSE_DOMAIN=` or with
`--credentials-file` and an emulator key.
