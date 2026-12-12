# Contributing to groundfog

Thanks for helping. This guide covers what to open first, how to set up, how to test, and what a
pull request needs to merge. Everyone taking part follows the
[Code of Conduct](CODE_OF_CONDUCT.md). Security vulnerabilities go through [SECURITY.md](SECURITY.md),
never a public issue or pull request.

## Issue first, or straight to a pull request?

- **Anything non-trivial starts as an issue**: a new Product, a new API surface, or a change in
  behaviour. Open it from one of the
  [issue forms](https://github.com/groundfog-dev/groundfog/issues/new/choose) and wait until triage
  labels it `ready-for-human` before you write code.
- **Small fixes are welcome as a pull request directly**: typos, docs, or an obvious bug fixed
  with a test.

Looking for something to start on? Issues labelled
[`good first issue`](https://github.com/groundfog-dev/groundfog/labels/good%20first%20issue) or
[`help wanted`](https://github.com/groundfog-dev/groundfog/labels/help%20wanted) have a narrow
scope and a clear test, and say which files to touch.

Triage uses these labels:

| Label | Meaning |
| --- | --- |
| `needs-triage` | A maintainer has yet to look at it |
| `needs-info` | Waiting on the reporter for more information |
| `ready-for-human` | Specified and ready for a contributor to build |
| `ready-for-agent` | Specified and ready for the maintainer's coding agent |
| `wontfix` | Will not be done |

## Setup

You need [just](https://github.com/casey/just#installation) 1.56.0 or later, Go (the version in
`go.mod`) and git. The rest depends on what you work on: a container runtime such as Docker for the
tests that run containers, OpenTofu (`tofu`) for `just e2e` and `just tofu`, and Node.js 26 with
pnpm for the Web console.

```sh
just          # lists the recipes
just doctor   # checks the tools, and names the recipes each missing one blocks
just build    # builds bin/groundfog
```

The recipes run on macOS, Linux and Windows, from any shell. [Development](#development) has
more on each one.

[CONTEXT.md](CONTEXT.md) is the project's glossary. You don't need to read it first, but look up a
term there when the code or an issue uses it in a specific sense (Product, Instance, Service, ...).

## Tests

```sh
just vet      # gofmt, go vet, ADR numbering
just test     # the Go tests
just race     # the Go tests with the race detector (needs a C compiler)
just e2e      # the Reference stack and Containerized Instance tests (container runtime and tofu)
```

`just test` runs alongside your own `groundfog` Instance, so there is no need to stop it. Tests that
need a container runtime skip themselves without one. `GROUNDFOG_NET_TESTS=0 just e2e` skips the
e2e steps that download from the internet.

For the Web console (`console/`):

```sh
cd console && pnpm install
pnpm lint && pnpm typecheck && pnpm test
just console-e2e   # Playwright on Chromium, Firefox and WebKit
```

CI also runs the longer suites (`just compat`, `just tofu`, `just conformance`, ...). You don't
need to run those locally unless your change is in their area.

## Development

`just doctor` fails when a required tool (just, Go, git) is missing or too old, and warns about
optional ones, naming the recipes each one blocks and how to install it. It checks the tools for
building and testing groundfog; `groundfog doctor` checks a host for running it.

```sh
just agent         # the Sidecar agent, bin/groundfog-linux-<arch> (needed off linux)
just vet race      # gofmt, vet, tests with -race
just fuzz          # each Go fuzz test for 30s (`just fuzz 5m`); their seeds run with the tests (ADR 0098)
just release       # static binaries for linux/darwin/windows × amd64/arm64, with the Web console
just cross         # the same binaries without building the console (no Node.js)
just cross-host    # only this host's binary, dist/groundfog-<os>-<arch>[.exe]
just vulncheck     # govulncheck: vulnerabilities the Go code calls
just licence-check # dependency licences against SRS 2.4.2 (Trivy)
just image-scan groundfog:check  # fixable HIGH/CRITICAL in a built image (Trivy)
```

The scans (ADR 0090) let a finding pass only through a scan exception in `.govulncheck-allow.json`,
`.trivyignore.yaml` or `.licence-exceptions.json` that names an issue and an expiry date. The Trivy recipes also need the
Trivy version `.github/install-trivy.sh` pins, which that script installs on Linux and macOS.

The recipes in the `justfile` need just 1.56.0 or later (brew, winget, scoop, or
`cargo install just`), and only the tools each recipe calls (go, git, pnpm, docker, npm); `just
doctor` checks them. They run from any shell: on Windows just runs them in Windows PowerShell,
with no Git Bash or other POSIX tools (ADR 0061). Their logic lives in `internal/devtool`. `just
build` writes `bin/groundfog.exe` on Windows. `just race` needs a C compiler for cgo. Recipes take
arguments in order: `just release v1.2.3`, `just generate latest`.

### Dependencies

Renovate keeps dependencies current (`renovate.json`, ADR 0082). Each Monday it opens one PR per
ecosystem for patch and minor updates. Majors wait on its Dependency Dashboard issue until approved
there, and nothing merges itself. Two kinds of pin stay manual: Product images, which a Product
image refresh moves (ADR 0084; runbook in [docs/product-images.md](docs/product-images.md)),
and the checksum-pinned tools (Helm, crane, ko, the Auth Proxy, Sonobuoy, OpenTofu), whose new
versions the dashboard only lists. A file that starts using one of the helper images, such as
`busybox`, goes into that image's list in `renovate.json`. `just test` names any file that is
missing from it.

### Web console

The Web console (`console/`) is Vite + React + TypeScript; `console/embed.go` embeds its
`dist/`. With Node.js 26 and pnpm:

```sh
bin/groundfog start                       # in one terminal
cd console && pnpm install && pnpm dev # /console/ with hot reload; other paths go to the API gateway
                                       # (GROUNDFOG_GATEWAY, default 127.0.0.1:4562)
pnpm lint && pnpm typecheck && pnpm test
pnpm gen:api                           # after editing internal/admin/openapi.yaml
just console-e2e                       # Playwright on Chromium, Firefox and WebKit
```

### Docs site

The docs site, [groundfog.dev](https://groundfog.dev), is Astro Starlight in `site/`, with its
pages in `site/src/content/docs/`. The release notes (`docs/releases/`) and the community files,
this one included, stay where they are and are read at build time. With Node.js 26 and pnpm:

```sh
just site-dev    # the site at http://localhost:4321/ with hot reload
just site        # builds site/dist/, failing on a broken internal link or #fragment
just site-docs   # regenerates the CLI, Admin API, configuration and coverage reference pages
```

The CLI reference, the Admin API reference, the configuration table and the coverage matrix are
generated (`internal/devtool/sitedocs`) from the command tree, `internal/admin/openapi.yaml`, the
config keys and the SRS's Products and Fidelity tables. `just test` fails while one is stale, so
a change to a flag, an Admin API operation, a config key or the SRS's Products runs `just
site-docs` in the same pull request. The site workflow builds and deploys the site at each release
tag (`docs/release.md`).

### Code layout

Each Service is an isolated package implementing `emu.Service`
(`internal/emu/emu.go`); cross-service contracts live in `internal/emu/xservice.go`.

API route tables and field-behaviour validation (REQUIRED, OUTPUT_ONLY, IMMUTABLE) are
generated into `internal/apidef` from the googleapis commit pinned in
`internal/apidef/apis.yaml` and from the discovery documents of the `google.golang.org/api`
version in `go.mod`. gRPC services get REST through `internal/transcode`, and the API gateway
checks every gRPC request against the generated tables. After a version bump, regenerate:

```sh
just generate                     # after go get google.golang.org/api@... or editing apis.yaml
just generate latest              # move the googleapis pin to master, then regenerate
go test ./internal/apidef         # TestDrift: the pin and the Go modules must agree
```

Annotations a real API doesn't enforce go in the `relax` lists of `apis.yaml`, each with its reason.

The acceptance suites (the Reference stack, client compatibility, the Conformance suite,
Kubernetes conformance and the OpenTofu acceptance) are described on the site's
[Acceptance suites](https://groundfog.dev/project/acceptance-suites/) page.

## Pull requests

1. Fork the repository and create a branch.
2. Make the change with its tests. Sign off every commit (see below).
3. Open a pull request. The template asks for the linked issue, what changed, and how you tested it.
4. CI must pass: the `ci-ok` check sums up every job. On your first pull request, a maintainer
   approves the first CI run; after that it runs on its own.
5. A maintainer reviews it and squash-merges it.

Contributors don't write ADRs or change the SRS. When your change alters behaviour an ADR in
[docs/adr/](docs/adr/) covers, a short "why" in the pull request is enough: the maintainer
writes or updates the ADR.

### DCO sign-off

groundfog uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO),
not a CLA. By signing off a commit you certify that you wrote it, or otherwise have the right to
submit it under the project's licence ([Apache-2.0](LICENSE)). Sign off with `-s`:

```sh
git commit -s
```

This adds a `Signed-off-by: Your Name <you@example.com>` line, whose email must match the commit's
author email. The `dco` CI job checks every commit of a pull request, docs-only ones included, and
applies to everyone, the maintainer too. To sign off commits you have already made:

```sh
git rebase --signoff origin/main
git push --force-with-lease
```

### AI-assisted contributions

Pull requests written with AI tools are welcome, on the same terms as any other. You must have read
and understood every line, be able to answer review questions about it, and sign off under the
DCO, which certifies the change as yours to submit. Large, low-effort generated pull requests may be
closed without a full review.

### CI on fork pull requests

Every CI job, e2e included, runs on fork pull requests on GitHub-hosted runners, with no secrets
and nothing extra needed from a maintainer. If you change a workflow, keep it that way:

- never trigger a workflow on `pull_request_target`
- no secrets in a job that runs on `pull_request`; a job that needs one belongs in a workflow that
  runs on a push, a tag or a schedule

`TestForkPRsUnprivileged` in `internal/devtool` checks every workflow for this.

## Getting help

Questions go to [Discussions Q&A](https://github.com/groundfog-dev/groundfog/discussions/categories/q-a);
see [SUPPORT.md](SUPPORT.md).
