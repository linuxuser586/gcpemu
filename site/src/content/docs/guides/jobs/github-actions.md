---
title: Use groundfog in GitHub Actions
description: The setup-groundfog action installs a verified groundfog release, starts an Instance with your Services and Seed file, and exports its environment to later steps.
sidebar:
  order: 5
---

```yaml
- uses: groundfog-dev/setup-groundfog@v0
  with:
    services: gcs,pubsub,sql
    seed: test/emu-seed.yaml
```

This installs the release binary after checking it against `SHA256SUMS`, and starts the
instance once the seed has been applied. It exports `groundfog env` to later steps. When the job
fails, it uploads the logs, request log, resource dump and kubeconfig as an artifact. The action
lives in [groundfog-dev/setup-groundfog](https://github.com/groundfog-dev/setup-groundfog),
with its own releases: `@v0` follows its latest 0.x release, and `@v0.1.0` pins one. Its
`version` input picks the groundfog release to install (default `latest`).

Under `CI=true`, which GitHub Actions sets, `groundfog` commands default to `--ephemeral`, JSON logs
and no Web console; an explicit flag, env var or config file setting wins
([Configuration](/reference/configuration/)).

Without the action, any step can run the binary or the
[container image](/guides/running/container-image/) itself. `groundfog env --shell github`
appends the variables to the file `$GITHUB_ENV` names, so later steps get them:

```yaml
- run: |
    groundfog start --detach --services gcs,pubsub --seed test/emu-seed.yaml
    groundfog env --shell github
```

Products that run containers (Cloud SQL, GKE, Cloud Build) need a
[container runtime](/guides/running/container-runtime/); GitHub's Linux runners have Docker.
