---
title: Verify a release
description: Check a groundfog release's signature, checksums, SBOM and SLSA provenance with cosign and the GitHub CLI.
sidebar:
  order: 4
---

Each release is a signed release: its release workflow signs it with keyless cosign. `SHA256SUMS.sigstore.json`
signs `SHA256SUMS`, which covers every binary. Each binary also has an SPDX SBOM
(`groundfog-<os>-<arch>.spdx.json`) and SLSA provenance, recorded as GitHub attestations. With
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/) and the
[GitHub CLI](https://cli.github.com/), in the directory you downloaded `SHA256SUMS`,
`SHA256SUMS.sigstore.json` and the binary to:

```sh
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
gh attestation verify groundfog-linux-amd64 --repo groundfog-dev/groundfog
```

Each release also carries its provenance as `groundfog.intoto.jsonl`, which verifies without
looking the attestation up:

```sh
gh attestation verify groundfog-linux-amd64 --bundle groundfog.intoto.jsonl --repo groundfog-dev/groundfog
```

## Releases named gcpemu

The project was called gcpemu, at `linuxuser586/gcpemu`, up to v0.19.2 (ADR 0104). Those releases
keep their original names and signer: the binaries are `gcpemu-<os>-<arch>`, the provenance asset
is `gcpemu.intoto.jsonl`, and the certificate identity above accepts both repositories. Their
attestations stay stored under the old owner, so look them up with `--owner linuxuser586`, or
verify the bundle with `--repo linuxuser586/gcpemu`:

```sh
gh attestation verify gcpemu-linux-amd64 --owner linuxuser586
gh attestation verify gcpemu-linux-amd64 --bundle gcpemu.intoto.jsonl --repo linuxuser586/gcpemu
```

Releases before v0.10.0-rc.2 have only `SHA256SUMS`: no signature, SBOM, provenance or
attestations.

## Images

The image is signed by digest in both registries (replace `X.Y.Z` with the version):

```sh
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com docker.io/groundfog/groundfog:X.Y.Z
cosign verify \
  --certificate-identity-regexp '^https://github.com/(linuxuser586/gcpemu|groundfog-dev/groundfog)/.github/workflows/release.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com ghcr.io/groundfog-dev/groundfog:X.Y.Z
```

The images of releases up to v0.19.2 are `docker.io/linuxuser586/gcpemu` and
`ghcr.io/linuxuser586/gcpemu`, and verify with the same identity.

A release whose signing fails is never published. If signing the image fails, its tags are
already pushed but unsigned, and `cosign verify` fails for them until the maintainer re-runs the
image job. See "Signing" in
[docs/release.md](https://github.com/groundfog-dev/groundfog/blob/main/docs/release.md).
