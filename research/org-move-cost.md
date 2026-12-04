# Cost of moving the repo to a GitHub organisation

Research for #1296 (map #1292). Facts, costs and a migration-path sketch only; the decision is #1298.
Researched 2026-12-04 against `main` at v0.18.0.

## Question

What breaks, what redirects, and what is the migration path if `linuxuser586/gcpemu` moves to a
GitHub organisation, possibly under a new name?

## Starting state (measured)

| Fact | Value | How measured |
| --- | --- | --- |
| Tracked files mentioning `linuxuser586` | 771 (1,961 lines) | `git grep -c linuxuser586` |
| ... of which Go files | 751 (381 `_test.go`, 370 non-test) | `git grep -l -- '*.go'` |
| Go import lines `"github.com/linuxuser586/gcpemu/..."` | 1,854 | `git grep -h` |
| Non-Go files | 20 (workflows, README, docs/release.md, justfile, go.mod, setup-gcpemu, Dockerfile, compat, testdata) | `git grep -l -- ':!*.go'` |
| Stars / forks | 0 / 0 | `gh api repos/linuxuser586/gcpemu` |
| Known Go importers of `emutest` on pkg.go.dev | 0 ("No known importers") | pkg.go.dev `?tab=importedby` |
| Docker Hub `linuxuser586/gcpemu` pulls | 2,836 | Docker Hub API `v2/repositories` |
| Clones, last 14 days | 6,307 (415 unique; mostly CI) | `gh api .../traffic/clones` |
| Actions secrets | `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN` | `gh secret list` |
| Rulesets | one repo ruleset on `main` (deletion, non_fast_forward, pull_request, required_status_checks; bypass: RepositoryRole 5 = admin) | `gh api .../rulesets` |
| OIDC subject | already immutable: `repo:linuxuser586@1167454/gcpemu@1408981538` | `gh api .../actions/oidc/customization/sub` |
| Cloud OIDC consumers in workflows | none (no `google-github-actions/auth` etc.) | `grep .github` |

The audience is still near zero, so every cost below grows after the launch, not before.

### Where the references are

| Category | Files | Changes needed on a move |
| --- | --- | --- |
| Go module path (`go.mod` + imports) | 751 Go files, `go.mod` | mechanical rewrite (see Go section) |
| `-X github.com/linuxuser586/gcpemu/internal/instance.Version` ldflags | `justfile` (2), `.github/workflows/ci.yml` (2) | rewrite with the module path |
| Image names | `release.yml` (6), `internal/agent/binary.go` `ImageRepos`, `cmd/gcpemu-echo/{main.go,Dockerfile}`, README, `docs/release.md`, `docs/releases/v0.13.0.md` | only if the image namespace moves |
| Signer identity / attestation `--repo` | `docs/release.md`, README, `setup-gcpemu/src/lib.js` `signerIdentity`, `setup-gcpemu/README.md` | must accept old and new owner |
| Action references | `setup-gcpemu/action.yml` (`author`, `base-url` default), `src/main.js` `repo`, README, `release.yml` comment | update; old path redirects on a transfer |
| Issue URLs | 36 lines; `internal/devtool/vulncheck.go` `issueURL` regexp enforces `https://github.com/linuxuser586/gcpemu/issues/N` in exception files | regexp must accept both, or exception files rewritten |
| Identifiers that are not locations | `internal/cli/loopback.go` launchd label `io.github.linuxuser586.gcpemu.loopback`; `compat/sdk/java/pom.xml` groupId; `compat/tofu/iam/main.tf` (an emulator fixture string) | leave alone (see below) |
| Prose | `AGENTS.md`, `docs/agents/*` | text edit |

## What GitHub redirects on a transfer

From [Transferring a repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/transferring-a-repository):

- Issues, PRs, wiki, stars and watchers move; "webhooks, services, secrets, and deploy keys" remain
  associated; commit history is preserved.
- "All links to the previous repository location are automatically redirected to the new location";
  `git clone`, `git fetch` and `git push` redirect (update remotes anyway).
- Creating a repository or fork at the old location "permanently deletes" the redirects.
- Repositories with a Marketplace action, or with more than 100 clones or 100 Actions uses in the
  prior week, have the old `OWNER/REPO` name **retired** (cannot be reused). gcpemu is well over the
  clone threshold, so `linuxuser586/gcpemu` would be retired: good for signature verification (no one
  can impersonate the old name), but it can never be recreated.
- Personal to organisation: issue assignments to non-members are cleared; the org's default
  permissions apply afterwards.
- Packages: "may transfer or lose their link, depending on the registry" (see GHCR below).
- GitHub Pages is not redirected (gcpemu has no Pages site today; relevant to the docs-site ticket).

REST API: [best practices](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api)
say clients should repeat a `301` at the `Location` header. `setup-gcpemu` calls
`https://api.github.com/repos/linuxuser586/gcpemu/releases/latest` with Node `fetch`, which follows
redirects by default, and downloads from `https://github.com/linuxuser586/gcpemu/releases/download`
(web redirect).

### Transfer vs rename: the `uses:` line

- Transfer, name kept: "When a repository admin transfers an action repository, GitHub automatically
  creates a redirect from the previous URL to the new URL, meaning workflows that use the affected
  action do not need to be updated."
  ([Publishing actions in GitHub Marketplace](https://docs.github.com/en/actions/how-tos/create-and-publish-actions/publish-in-github-marketplace)).
  Community reports exist of `uses:` not resolving after a move (e.g.
  [googleapis/release-please-action#980](https://github.com/googleapis/release-please-action/issues/980)),
  so verify with a dry run.
- Rename: "Any workflow that uses that action will fail with the error `repository not found`"; the doc
  advises creating a new repo under the new name and archiving the old one
  ([Renaming a repository](https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository)).
  `linuxuser586/gcpemu/setup-gcpemu@v0` therefore **breaks on any rename** of the repo, whether
  before, during or after the transfer.

## What does not transfer, or needs redoing

| Item | Effect | Source |
| --- | --- | --- |
| GHCR package `ghcr.io/linuxuser586/gcpemu` | Stays owned by the user; its link to the repo is removed and "GitHub Actions workflows tied to the repository lose access". The release job's `GITHUB_TOKEN` push to it fails after the move. | [About permissions for GitHub Packages](https://docs.github.com/en/packages/learn-github-packages/about-permissions-for-github-packages) |
| Docker Hub `docker.io/linuxuser586/*` | Not a GitHub object; nothing moves. Docker Hub has no namespace redirect; moving means pull, retag, push to the new namespace. | [Docker: move images](https://docs.docker.com/docker-hub/repos/manage/hub-images/move/) |
| Docker Hub organisation | Creating one goes through choosing a subscription and payment; converting the personal Docker ID to an org is permanent, gives it a Team subscription, signs the user out and kills its PATs. The [Docker-Sponsored Open Source](https://docs.docker.com/docker-hub/repos/manage/trusted-content/dsos-program/) programme (badge, no pull rate limit for users) does not say it covers an org subscription. | [Create an org](https://docs.docker.com/admin/organization/orgs/), [Convert an account](https://docs.docker.com/admin/organization/convert-account/) |
| Ruleset bypass actor | RepositoryRole 5 (admin) carries over as a repo ruleset, but in an org the org owners/roles also apply. Re-check `main` protection right after the move (cf. #1109 on Admin bypass). | transfer doc: org defaults apply |
| Actions settings | Repo-level `allowed_actions: all`; an org policy can override it (an org that restricts actions would block third-party actions in CI). | transfer doc |
| Renovate | `renovate.json` has no owner references, but the Mend Renovate GitHub App is installed per account; it must be installed on the org and granted the repo. | Renovate config / GitHub Apps model |
| Secrets | Stay (transfer doc). `DOCKERHUB_*` keep working while images stay at `docker.io/linuxuser586`. | transfer doc |
| OIDC `sub` | Changes owner part (`repo:ORG@ORG-ID/gcpemu@1408981538`); "Repository renames and transfers after July 15, 2026 also move to the immutable subject format." No gcpemu workflow consumes it, so no break. | [OIDC reference](https://docs.github.com/en/actions/reference/security/oidc) |

## Go module path

- The module path is the `module` line in `go.mod`; the go command requires the module directive to
  match the path the module was required under (`go: ... module declares its path as: X but was
  required as: Y`). After the move, new versions with `module github.com/ORG/gcpemu` cannot be fetched
  as `github.com/linuxuser586/gcpemu` even though git redirects.
- Old versions stay fetchable: proxy.golang.org "do[es] not accept requests to remove cached modules"
  and keeps them unless the licence forbids caching ([proxy.golang.org FAQ](https://proxy.golang.org/));
  pkg.go.dev keeps showing them ([pkg.go.dev/about](https://pkg.go.dev/about)).
- Deprecating the old path: a comment paragraph starting `Deprecated:` above the `module` line marks a
  module deprecated ([go.mod reference, module directive](https://go.dev/ref/mod#go-mod-file-module-deprecation)).
  To reach users of the old path it must be **tagged while `go.mod` still says the old path**, e.g. a
  final `v0.18.x` with `// Deprecated: use github.com/ORG/gcpemu`. `retract` only hides versions of the
  same module path ([retract directive](https://go.dev/ref/mod#go-mod-file-retract)), so it does not
  redirect anyone to the new path.
- Vanity import path: `<meta name="go-import" content="root-path vcs repo-url">` served over HTTPS at
  the vanity URL lets `go.<domain>/gcpemu` point at any host, so a later repo move needs only the meta
  tag changed ([Finding a repository for a module path](https://go.dev/ref/mod#vcs-find)). Cost: own a
  domain forever and keep an HTTPS endpoint answering `?go-get=1` for the module root and every
  sub-package path; if the domain lapses, the module path is lost (and can be squatted). It is still
  one break now (old path to vanity path), not zero.
- Rewrite size: 1,854 import lines in 751 files plus 4 ldflags strings; mechanical
  (`go mod edit -module` plus a path substitution, then `gofmt`), one PR, but it conflicts with every
  open branch.
- External impact today: zero known importers. gcpemu is used mainly as a binary, image and Action;
  `emutest` is the only public Go API surface.

## Signatures and attestations (cosign, SLSA)

- GitHub Actions keyless certificates carry the signing workflow URL as the identity, e.g.
  `https://github.com/OWNER/REPO/.github/workflows/WORKFLOW@refs/...`
  ([Sigstore CI quickstart](https://docs.sigstore.dev/quickstart/quickstart-ci/)); Fulcio also records
  Source Repository URI (name), Build Signer URI (`job_workflow_ref`), and immutable Source Repository
  Identifier and Owner Identifier (`repository_id`, `repository_owner_id`)
  ([Fulcio OID info](https://github.com/sigstore/fulcio/blob/main/docs/oid-info.md)).
- Past releases (v0.x up to the move) stay signed by `https://github.com/linuxuser586/gcpemu/...`;
  certificates cannot be changed. Future releases are signed by `https://github.com/ORG/gcpemu/...`
  (or the new name).
- So the documented regexp in `docs/release.md` and README must become, for both eras:
  `^https://github.com/(linuxuser586|ORG)/gcpemu/.github/workflows/release.yml@refs/tags/v`.
  Accepting the old owner stays safe because the user keeps the `linuxuser586` account and GitHub
  retires the old repo name (see above).
- `gh attestation verify --repo OWNER/REPO` checks the certificate's SourceRepository,
  SourceRepositoryOwner and SAN against the given name; with `--bundle` it "cannot detect whether the
  repository or owner has since been renamed"
  ([gh attestation verify](https://cli.github.com/manual/gh_attestation_verify)). Old releases will need
  `--repo linuxuser586/gcpemu`; whether the online lookup finds pre-move attestations under the new
  name is **not documented**: test in the dry run.
- `setup-gcpemu` `signerIdentity(tag)` exact-matches `https://github.com/linuxuser586/gcpemu/...@refs/tags/<tag>`.
  A copy of the Action that predates the change, pinned by SHA or by an exact tag, with
  `version: latest`, **fails hard** on the first post-move release (by design, NFR-SEC-005). Callers on
  the moving `@v0` tag get the fix if a both-owners `signerIdentity` ships in a release before the move.

## Images

- `internal/agent/binary.go` `ImageRepos` makes every installed release binary pull **its own
  version** from `ghcr.io/linuxuser586/gcpemu` then `docker.io/linuxuser586/gcpemu`. Those
  repositories and tags must never be deleted, whatever is decided; old binaries keep using them.
- GHCR: the release job must push to `ghcr.io/ORG/gcpemu` after the move (free for public packages),
  or authenticate to the user namespace with a PAT. Users and docs switch to the new name; the old
  package stays as an archive.
- Docker Hub: cheapest is to keep `docker.io/linuxuser586/gcpemu` and `gcpemu-echo` unchanged
  (secrets keep working). Moving needs a Docker Hub org (subscription, or DSOS if it covers it) and
  either dual-pushing for a period or a one-time retag; there is no redirect.

## Identifiers to leave alone

- launchd label `io.github.linuxuser586.gcpemu.loopback`: an identifier written into
  `/Library/LaunchDaemons` on users' Macs; renaming it orphans installed daemons unless
  `loopback uninstall` removes both labels. Keeping it costs nothing.
- `compat/sdk/java/pom.xml` groupId: an unpublished test POM.
- `compat/tofu/iam/main.tf` `repository_owner == "linuxuser586"`: a string in an emulator fixture,
  not a real trust policy.

## Cost summary

| Option | One-off cost | Lasting cost | What breaks for users |
| --- | --- | --- | --- |
| A. Stay on `linuxuser586` | none | none | nothing |
| B. Transfer to org, keep name `gcpemu`, module `github.com/ORG/gcpemu` | 1 rewrite PR (~751 files); dual-owner verification docs and `signerIdentity`; GHCR to `ghcr.io/ORG`; Renovate app install; ruleset/Actions policy check; deprecation tag on old path | none beyond documenting both signer owners | Go: old path frozen at last version (0 known importers). Action: redirected. Pinned old setup-gcpemu + `latest`: fails. |
| C. B plus vanity path `go.<domain>/gcpemu` | B plus domain and `go-import` endpoint | domain and HTTPS endpoint forever | as B, but no Go break on any later move |
| D. Transfer **and rename** | B plus binary/image/doc renames (naming ticket) | as B | additionally every `uses: linuxuser586/gcpemu/setup-gcpemu@vX` fails with `repository not found` |

## Migration path sketch (for option B; C and D add steps)

1. Before the move, in the current repo: ship a release whose `setup-gcpemu` `signerIdentity` and
   `docs/release.md` accept both owners, and whose `go.mod` carries `// Deprecated: use github.com/ORG/gcpemu`.
2. Dry run: transfer a scratch repo with a signed release and an Action to a test org; check `uses:`
   redirect, `cosign verify`, `gh attestation verify` for pre-move artefacts, and the ruleset.
3. Create the org; install Renovate on it; set Actions policy to match; transfer the repo (name kept).
4. Immediately check the `main` ruleset and bypass actors, secrets, webhooks, Dependabot.
5. One PR: module path rewrite, ldflags, `issueURL` regexp (accept both), image names for GHCR,
   README/docs, `setup-gcpemu` defaults, `AGENTS.md`.
6. Release: images to `ghcr.io/ORG/gcpemu` (and Docker Hub as decided); verify both signer eras.
7. Never delete the old GHCR package or Docker Hub repos; never create `linuxuser586/gcpemu` again.

## Open (not answerable from the docs)

- Does `gh attestation verify --repo ORG/gcpemu` (online) find attestations created before the move?
- Does `uses:` redirect reliably for a sub-directory action (`OWNER/REPO/setup-gcpemu@v0`)?
- Does Docker-Sponsored Open Source cover a Docker Hub organisation's subscription?
