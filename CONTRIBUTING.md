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

The recipes run on macOS, Linux and Windows, from any shell. The README's
[Development](README.md#development) section has more on each one.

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
