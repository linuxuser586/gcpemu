---
title: Install groundfog
description: Install groundfog as a release binary, run it as a container image, or set it up in GitHub Actions.
sidebar:
  order: 1
---

groundfog is one static binary for Linux, macOS and Windows, on amd64 and arm64. Install it in one
of three ways.

## Release binary

Download `groundfog-<os>-<arch>` (`groundfog-<os>-<arch>.exe` on Windows) and `SHA256SUMS` from the
[latest release](https://github.com/groundfog-dev/groundfog/releases/latest), check the binary
against the sums, and put it on `PATH` as `groundfog`:

```sh
sha256sum -c --ignore-missing SHA256SUMS
install -m 755 groundfog-linux-amd64 ~/.local/bin/groundfog
groundfog version
```

No installer or administrator rights are needed. Each release is signed, with an SBOM and SLSA
provenance for every binary: [Verify a release](/get-started/verify-a-release/) checks them. On
Windows, see [Windows](/guides/running/windows/).

Cloud SQL, GKE, Cloud NAT, Cloud Build and the Managed emulators run containers, so they need a
container runtime such as Docker or Podman ([Container runtime](/guides/running/container-runtime/)).
Every other Service runs without one. `groundfog doctor` checks the host.

## Container image

Each release is also a multi-arch (amd64, arm64) distroless image, running as a non-root user, at
`docker.io/groundfog/groundfog` and `ghcr.io/groundfog-dev/groundfog`:

```sh
docker run -d --name groundfog -p 4562:4562 -p 4443:4443 -p 8085:8085 \
  -v groundfog:/data groundfog/groundfog:0
docker exec groundfog /groundfog status
```

[Container image](/guides/running/container-image/) covers the admin token, trusting its CA,
Cloud SQL and GKE through the Docker socket, and VM runtimes.

## GitHub Actions

```yaml
- uses: groundfog-dev/setup-groundfog@v0
  with:
    services: gcs,pubsub,sql
    seed: test/emu-seed.yaml
```

[GitHub Actions](/guides/jobs/github-actions/) has the rest.

## From source

With [just](https://github.com/casey/just#installation) 1.56.0 or later and Go, `just build` writes
`bin/groundfog`, with the Web console when pnpm is on `PATH`. The
[contributing guide](/project/contributing/) has the details.

Next: [first run](/get-started/first-run/).
