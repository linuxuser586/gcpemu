---
title: Cloud Build emulator
description: groundfog runs Cloud Build steps as real containers against a per-Instance Docker daemon, with substitutions, secrets, logs in Cloud Storage and Build triggers.
---

groundfog's `build` Service emulates the Cloud Build API v1 (gRPC and REST, global and regional),
with Operations. Steps run as real containers. It is a Runtime Service, so it needs a
[container runtime](/guides/running/container-runtime/).

## What works

- Steps run in order or by `waitFor` as containers sharing `/workspace`, with `script`,
  `allowFailure`/`allowExitCodes` and volumes
- `timeout` and `queueTtl` on the [emulator clock](/get-started/first-run/#the-emulator-clock);
  `build.concurrency` (default 4) Builds at once
- Sources from Cloud Storage (`storageSource`, as `gcloud builds submit` uploads it) or a public
  Git URL (`gitSource`)
- Step logs written as they run to `log-BUILD_ID.txt` in the Build's `logsBucket`
- Steps run as the Build's `serviceAccount` (the Compute Engine default without one; naming one
  needs `iam.serviceAccounts.actAs`) and reach the Instance by real hostname through the Build
  agent, with the metadata server, the Instance CA trusted and an Artifact Registry proxy
- Substitutions (`substitutionOption`, `dynamicSubstitutions`) and `availableSecrets.secretManager`
- Build triggers (global and regional) run by `triggers.run`, Pub/Sub messages (`pubsubConfig`) and
  webhooks (`webhookConfig`), with SCM events recorded; worker pools recorded

| Fidelity | Behaviour |
| --- | --- |
| Real | Build steps, Docker daemon |
| Faithful | Builds API, Build triggers, substitutions, secrets, logs in Cloud Storage, `cloud-builds` notifications |
| Recorded | Machine type, disk size, worker pools, logging mode, SCM-event triggers |

Unlike GCP, Builds share one image cache (ADR 0016), steps are not on the `cloudbuild` network
themselves, and steps reach the metadata server at the Build agent's address
(`GCE_METADATA_HOST`), not 169.254.169.254. [Fidelity](/concepts/fidelity/) explains the levels.

## Concurrency and Reset

`build.concurrency` in `groundfog.yaml` (`GROUNDFOG_BUILD_CONCURRENCY`,
`--build-concurrency`, default 4) caps how many Builds are `WORKING` at once; the rest wait
`QUEUED` until their `queueTtl` passes. A Reset cancels every Build and removes its containers
and volumes, and keeps the Build daemon's cache; a Build that was `QUEUED` or `WORKING` when a State snapshot was saved restores as
`INTERNAL_ERROR`.

## The steps' environment

Build steps get the environment of a GKE pod from the Build agent, one Sidecar agent per Instance
on the Build network: `gcloud` and client-library steps need no Endpoint override. The agent is
the steps' DNS server and answers `metadata.google.internal`, the Google front end's hostnames
and every `LOCATION-docker.pkg.dev` with its own address, where it relays `:443` to the front end,
serves the metadata server as the step's Build's service account on `:80` and proxies Artifact
Registry over plain HTTP on `:5000` with that account's token. Under `enforce` a step's call to a
Google API without credentials is refused, as from a GKE pod (see
[Real hostnames](/guides/networking/real-hostnames/#gke-pods)).

Every step gets `/var/run/docker.sock` of the Build daemon (ADR 0016), one privileged
Docker-in-Docker container per Instance (`docker:29.10.1-dind`) started with the first Build, so
`gcr.io/cloud-builders/docker` and `docker` steps build, run and push images unmodified, and
`docker run --network=cloudbuild` reaches containers started earlier by name. Unlike on GCP, the
steps themselves are not on `cloudbuild`, so a step reaches such a container only from another
container on it, not by name from the step. The host runtime
only ever runs the daemon and the step containers. Its image cache is a volume that survives
Builds, Reset and restarts of a Persistent Instance, and is removed with the Instance's data;
unlike on GCP, Builds share it. `GET /_emu/v1/build/daemon` reports its size, and
`POST /_emu/v1/build/daemon/prune` empties it. The containers steps start in the daemon are
removed once no Build runs. The daemon reaches every `LOCATION-docker.pkg.dev` through the
Build agent's registry proxy, with the credentials the docker CLI sends it: every Build's
`/builder/home/.docker/config.json` holds its service account's for every Artifact Registry
location, as on Cloud Build. Once the steps succeed, `images` (and `artifacts.images`) are pushed
and listed with their digests in `results.images`, and the files `artifacts.objects.paths` match
in `/workspace` are uploaded under `artifacts.objects.location`, with the manifest
`artifacts-BUILD_ID.json`, `results.artifactManifest` and `results.numArtifacts`; Maven, Python,
npm and Go artifacts answer `UNIMPLEMENTED`. A runtime that refuses privileged containers, such
as Docker with userns-remap, fails every Build saying so, and `groundfog doctor` flags it. Every step gets the Instance CA
bundle at `/etc/groundfog/certs/ca-certificates.crt` and over `/etc/ssl/certs/ca-certificates.crt`,
`SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE` and `NODE_EXTRA_CA_CERTS` set to it, and `GCE_METADATA_HOST`
and `GCE_METADATA_IP` set to the agent's address; unlike on GCP, the metadata server is not at
169.254.169.254, which steps cannot route to. The legacy `PROJECT_NUMBER@cloudbuild.gserviceaccount.com`
exists in every Project with Cloud Build Service Account (`roles/cloudbuild.builds.builder`) on it.

## Sources and logs

A Build's source is a `storageSource` tarball (gzipped, plain or zip), extracted into `/workspace`
at the `generation` given (a generation that is gone fails the Build `FETCH_SOURCE_FAILED`), or a
`gitSource` cloned at its `revision` (branch, tag or commit) with the `alpine/git` image. Other
sources answer `UNIMPLEMENTED`. Every step's output goes to `log-BUILD_ID.txt` in the Build's
`logsBucket` while it runs, under its path prefix if it has one; without one the Build gets
`gs://PROJECT_NUMBER.cloudbuild-logs.googleusercontent.com`, which the emulator creates.
`options.logging` is recorded, and the log always goes to Cloud Storage. `logUrl` opens the Build in
the Web console.

## Substitutions and secrets

Substitutions expand when the Build is created, in each step's `name`, `args`, `env`, `dir` and
`entrypoint`, in `images`, `tags`, `logsBucket`, `artifacts` and each `availableSecrets` `versionName`,
and the Build shows the expanded values. The built-ins are `$PROJECT_ID`, `$PROJECT_NUMBER`, `$BUILD_ID`,
`$LOCATION`, `$SERVICE_ACCOUNT` and `$SERVICE_ACCOUNT_EMAIL`. The source and Build trigger ones, such as
`$COMMIT_SHA` and `$BRANCH_NAME`, are empty unless something sets them. User `$_KEY` and `${_KEY}`
substitutions expand too, and `$$` is a literal `$`. As on GCP, a `script` isn't substituted. Under
`options.substitutionOption: MUST_MATCH` (the default), an unused user substitution or a `$_KEY`
with no value fails `builds.create` with `INVALID_ARGUMENT`. `ALLOW_LOOSE` allows both. A `$KEY` that
isn't a built-in always fails. `options.dynamicSubstitutions` enables bash parameter expansion
(`${_SHA:0:7}`, `${_REF##*/}`, `${_X/a/b}`, `${_X,,}`, ...) and lets user values refer to other
substitutions.

`availableSecrets.secretManager` versions are read as the Build's service account
when it starts, so under `enforce` the account needs `secretmanager.versions.access`. A version
that can't be read fails the Build. Each payload is set as its `env` in the steps that list it in
`secretEnv` (or in `options.secretEnv`), and shows as `[REDACTED]` in the log, along with each line of
a multi-line payload that is 8 characters or longer. Unlike on GCP as far as is known, this masking
is deliberate emulator behaviour. Cloud KMS `secrets` and `availableSecrets.inline` answer
`UNIMPLEMENTED`.

## Build triggers

Build triggers are created, read (by ID or name), listed, patched and deleted at
`projects/*/triggers` and `projects/*/locations/*/triggers`. A Build trigger's Build is its inline
`build`, or the Build config file its `filename` (with `sourceToBuild`) or `gitFileSource` names,
read from the public Git repository with the `alpine/git` image. Its source is `sourceToBuild`, or
else the `build`'s own `gitSource` or `storageSource`; `triggers.run` builds at the branch, tag or
commit its source names, and adds that source's `substitutions`. A `pubsubConfig` Build trigger makes
the push subscription `gcb-TRIGGER` (`gcb-LOCATION-TRIGGER` for a regional one) to its topic,
reported in `pubsubConfig.subscription` and deleted with the Build trigger, and starts one Build per
message, a Cloud Storage notification to the topic included. `triggers.webhook` starts a Build of a
`webhookConfig` Build trigger when its `secret` query parameter is the payload of the Build trigger's
Secret Manager secret version, read as `service-PROJECT_NUMBER@gcp-sa-cloudbuild.iam.gserviceaccount.com`;
a wrong or missing secret is refused with `PERMISSION_DENIED`. The Build trigger's `substitutions` bind
to the push or webhook body, as on GCP: `$(body.message.data)` (the decoded data as sent, with JSON
data walked further, as in `$(body.message.data.tag)`), `$(body.message.attributes.KEY)`, `$(body.ref)`. Its
Builds get `$TRIGGER_NAME`, `$TRIGGER_BUILD_CONFIG_PATH` and, from the Git revision they build,
`$BRANCH_NAME`, `$TAG_NAME`, `$REF_NAME`, `$COMMIT_SHA`, `$REVISION_ID`, `$REPO_NAME` and
`$REPO_FULL_NAME`, `buildTriggerId` and the tag `trigger-ID`. `github`, `triggerTemplate` and
`repositoryEventConfig` are Recorded: no SCM event fires them, and running one without
`sourceToBuild` answers `UNIMPLEMENTED`, as do `autodetect` and Cloud Source Repositories. `filter`,
`includedFiles` and `ignoredFiles` are Recorded. Worker pools are Recorded: they are created,
patched and deleted through Operations, and a Build naming one in `options.pool.name` runs on the
Build daemon like any other. A Seed file's `build` section declares Build triggers and worker pools,
which `groundfog export` writes back.

## gcloud builds submit

gcloud can't stream the log outside Host mode (SRS 11.3): it reads it from
`storage.UNIVERSE_DOMAIN`, ignoring endpoint overrides, so `gcloud builds submit` fails even when
the Build succeeds, and `--suppress-logs` doesn't help, since gcloud still reads the log. Pass
`--async`, or set `options.logging: NONE` in the build config, which makes gcloud wait without
reading the log and exit non-zero for a failed Build. Then read the log with
`gcloud storage cat gs://BUCKET/log-BUILD_ID.txt`, in the Web console or at `logUrl`. In Host mode,
`eval "$(groundfog env --no-universe)"` points gcloud at `storage.googleapis.com`, and the log streams.
