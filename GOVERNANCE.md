# Governance

groundfog is a young project with one maintainer. This file says who decides what, how someone
takes on more of the project, and the rules that protect `main`.

## Roles

- **Contributor**: anyone who opens an issue, answers a question, reviews or sends a pull request.
- **Triager**: holds GitHub's Triage role. Labels, routes and closes issues and pull requests
  (see [CONTRIBUTING.md](CONTRIBUTING.md) for the triage labels).
- **Maintainer**: holds GitHub's Maintain role. Reviews and merges pull requests, cuts releases and
  makes design decisions. Maintainers are members of the `@groundfog-dev/maintainers` team.

[MAINTAINERS.md](MAINTAINERS.md) lists the current triagers and maintainers.

## Decisions

For now the project has a BDFL (benevolent dictator for life): the maintainer listed as BDFL in
[MAINTAINERS.md](MAINTAINERS.md). Maintainers decide by lazy consensus: a proposal stands unless a
maintainer objects, and the BDFL breaks ties. Design decisions are recorded as ADRs in
[docs/adr/](docs/adr/), which maintainers write.

## Becoming a triager or maintainer

Each step, contributor to triager and triager to maintainer, is by BDFL nomination after sustained
good work. As a guide: about 5 merged non-trivial pull requests, or regular quality triage, over
about 3 months. The nomination is a pull request that adds the person to
[MAINTAINERS.md](MAINTAINERS.md).

## Rules for `main`

A ruleset protects `main`:

- Every change lands through a pull request, as a squash merge. The `ci-ok` check must pass.
- The DCO check runs on the pull request's commits, so a squash merge keeps their
  `Signed-off-by:` lines in its message.
- A repository admin can bypass the ruleset only from a pull request, where the override is
  deliberate and visible. Nobody pushes to `main` directly.
- While there is one maintainer, a pull request needs **no approvals**, since nobody can approve
  their own. [CODEOWNERS](.github/CODEOWNERS) requests a maintainer's review on every pull request,
  but that review is not required.
- **When a second maintainer joins**, the ruleset changes to require **1 approval and a code-owner
  review**.

## Changing this

Governance is revisited once there are 3 or more maintainers. Until then, changes to this file go
through a pull request like any other.
