# GitHub discoverability and community health: what counts, and where gcpemu stands

Research for #1294 (map #1292). Facts and a gap list only; the decisions belong to #1299 (contributor flow) and #1300 (governance). Repo state was read on 2026-12-04 through `gh api` and the files at `origin/main` (790c6f5, v0.18.0).

## 1. How people find a repository on GitHub

**Search.** Repository search with no `in:` qualifier matches only the **name, description and topics**; the README is searched only with `in:readme`. Other qualifiers people use to narrow results include `topic:`, `language:`, `license:`, `stars:`, `pushed:`, `good-first-issues:>n`, `help-wanted-issues:>n`, `is:sponsorable` and `has:funding-file`. ([Searching for repositories](https://docs.github.com/en/search-github/searching-on-github/searching-for-repositories))

**Ranking.** The sort options are relevance (the default), stars, forks and recently updated. GitHub does not document what goes into relevance. ([Sorting search results](https://docs.github.com/en/search-github/getting-started-with-searching-on-github/sorting-search-results)) The only documented levers are therefore the text fields above, plus stars and recent activity as sort keys.

**Topics.** Up to 20 per repository. Each is lowercase letters, numbers and hyphens, at most 50 characters. Topics show on the repository page and link to `github.com/topics/<topic>`, which lists other repositories with the same topic. They are searchable with `topic:`. GitHub suggests topics for public repositories, and featured topics are curated through the `github/explore` repository. ([Classifying your repository with topics](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/classifying-your-repository-with-topics))

**README.** GitHub renders a README from `.github/`, the root or `docs/`, in that order of precedence. Every heading gets an anchor and the page gets an outline (a table of contents). Relative links work. Anything past 500 KiB is truncated. ([About READMEs](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes))

**Social preview.** This is the image shown when the repository link is shared. Without one, the link shows basic repository information and the owner's avatar. It takes a PNG, JPG or GIF under 1 MB, at least 640×320, with 1280×640 recommended. ([Customizing your repository's social media preview](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/customizing-your-repositorys-social-media-preview))

**Contributor-facing labels.** A `good first issue` label on a public repository makes those issues findable by label search. GitHub also surfaces "approachable" issues "in various places on GitHub" by algorithm, and the label makes surfacing more likely. ([Encouraging helpful contributions with labels](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/encouraging-helpful-contributions-to-your-project-with-labels)) `good-first-issues:>n` and `help-wanted-issues:>n` are search qualifiers (see Search above).

## 2. Community profile and health files

**The checklist** (Insights → Community standards) checks README, CODE_OF_CONDUCT, LICENSE, CONTRIBUTING and issue templates. Issue templates count only when they are in `.github/ISSUE_TEMPLATE`, with valid `name:` + `about:` (Markdown) or `name:` + `description:` (issue forms). ([About community profiles](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/about-community-profiles-for-public-repositories)) The REST endpoint `GET /repos/{o}/{r}/community/profile` also reports `description`, `documentation` and `pull_request_template`, and gives `health_percentage` as the share of recommended files present. The formula is not published. ([Community metrics API](https://docs.github.com/en/rest/metrics/community))

**Where files live** ([Creating a default community health file](https://docs.github.com/en/communities/setting-up-your-project-for-healthy-contributions/creating-a-default-community-health-file)):

| File | Location |
| --- | --- |
| CODE_OF_CONDUCT.md, CONTRIBUTING.md, SECURITY.md, SUPPORT.md, ACCESSIBILITY.md | root, `docs/` or `.github/` (precedence `.github` → root → `docs`) |
| Issue templates / forms + `config.yml` | `.github/ISSUE_TEMPLATE/` |
| Discussion category forms | `.github/DISCUSSION_TEMPLATE/` |
| FUNDING.yml | `.github/` |
| VULNERABILITY_REPORT.yml | `.github/` (customises the private-vulnerability-report form) |
| CODEOWNERS | `.github/`, root or `docs/` (first found wins) ([About code owners](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners)) |
| LICENSE | per repository; cannot be an account-wide default |

An account-level public `.github` repository can provide defaults for every repository without its own copy. This matters if the repo moves to an organization, a question for the repo-home ticket.

**Issue forms and the chooser.** Issue forms are YAML with structured fields (GitHub still calls them public preview). `.github/ISSUE_TEMPLATE/config.yml` takes `blank_issues_enabled: false` and `contact_links`, entries with name, url and about that send questions to Discussions or security reports elsewhere. Templates take effect only once they are on the default branch. ([Configuring issue templates](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/configuring-issue-templates-for-your-repository))

**CODEOWNERS** requests owners' reviews automatically, and with "require review from Code Owners" (a branch protection rule or ruleset) it gates merges. ([About code owners](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners))

**FUNDING.yml** feeds the Sponsor button, which also needs the **Sponsorships** feature enabled in Settings. Supported keys: `github` (one organization or up to 4 usernames), `open_collective`, `ko_fi`, `liberapay`, `patreon`, `polar`, `buy_me_a_coffee`, `thanks_dev`, `tidelift`, `issuehunt`, `community_bridge`, `custom` (up to 4 URLs). ([Displaying a sponsor button](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository))

**SECURITY.md** should state the supported versions and how to report a vulnerability. ([Adding a security policy](https://docs.github.com/en/code-security/getting-started/adding-a-security-policy-to-your-repository)) Private vulnerability reporting adds a "Report a vulnerability" button on the Advisories page. Its form can be customised with `VULNERABILITY_REPORT.yml`. ([Configuring private vulnerability reporting](https://docs.github.com/en/code-security/security-advisories/working-with-repository-security-advisories/configuring-private-vulnerability-reporting-for-a-repository)) The GitHub docs do not say SECURITY.md is required alongside private reporting. Scorecard and the Best Practices badge, however, look for a published policy (§4, §5).

## 3. Discussions

An admin or anyone with write access enables Discussions under Settings → Features. ([Discussions quickstart](https://docs.github.com/en/discussions/quickstart)) It creates six default categories: Announcements (announcement format), General, Ideas, Show and tell (open-ended), Polls, and Q&A (question/answer, with marked answers). ([Managing categories](https://docs.github.com/en/discussions/managing-discussions-for-your-community/managing-categories-for-discussions)) Issues can be converted to discussions, and discussions to issues. An issue-chooser `contact_links` entry can send questions to Discussions (§2). Discussions also meets the Best Practices `discussion` criterion: searchable, linkable by URL, open to newcomers (§5).

## 4. OpenSSF Scorecard

Source: [Scorecard checks](https://github.com/ossf/scorecard/blob/main/docs/checks.md) and [scorecard-action](https://github.com/ossf/scorecard-action).

**Results and badge.** Both `api.scorecard.dev/projects/github.com/linuxuser586/gcpemu` and the older `api.securityscorecards.dev` return **404** today, so no Scorecard result is published for this repo. The scorecard-action with `publish_results: true` publishes one. It needs `id-token: write` on that job only, and no workflow-level write permissions. The badge is `https://api.scorecard.dev/projects/github.com/<owner>/<repo>/badge`.

The table below is this research's estimate of each check against the repo as it is now. Scorecard has not run on this repo.

| Check (risk) | What full marks need | gcpemu today |
| --- | --- | --- |
| Binary-Artifacts (High) | no generated executables in the repo | Likely pass: no binaries tracked. `setup-gcpemu/dist/*.js` is bundled JS, not an executable type the check names |
| Branch-Protection (High) | Tiered. T1 = no force push or deletion; T2 = ≥1 reviewer + PRs required + last-push approval; T3 = a required status check; T4 = 2 reviewers + code-owner review; T5 = dismiss stale reviews + admins included. Any bypass actor makes EnforceAdmins false | Ruleset `main` on `~DEFAULT_BRANCH`: deletion and non-fast-forward blocked (T1), PR required with **0** approvals, required check `ci-ok`, **bypass: Admin role, always**. T2 fails (0 reviewers, no last-push approval), so the score stalls at T1 even though T3's status check exists |
| CI-Tests (Low) | tests run on recent merged PRs | Pass: `ci` runs on `pull_request` |
| CII-Best-Practices (Low) | badge: passing 5, silver 7, gold 10, in progress 2 | 0: no bestpractices.dev project |
| Code-Review (High) | recent changes approved by someone other than the author; bot approvals don't count | Low: one human maintainer and 0 required approvals. Renovate PRs count as unreviewed bot changes |
| Contributors (Low) | ≥3 organizations among recent committers, each with ≥5 commits | Low: contributors are `linuxuser586` and `renovate[bot]` |
| Dangerous-Workflow (Critical) | no `pull_request_target` or `workflow_run` with PR checkout; no untrusted context values in `run:` | Likely pass: neither trigger is used in `.github/workflows/` |
| Dependency-Update-Tool (High) | Dependabot or Renovate configured | Pass: `renovate.json` (ADR 0082). Dependabot vulnerability alerts are on; Dependabot security updates are off |
| Fuzzing (Medium) | OSS-Fuzz, ClusterFuzzLite, or language fuzz tests (Go native `FuzzXxx` counts) | Fail: no `Fuzz*` functions in the 578 `_test.go` files |
| License (Low) | LICENSE file at top level, FSF/OSI approved | Pass: Apache-2.0 |
| Maintained (High) | ≥1 commit/week over 90 days; repo older than 90 days | Pass: created 2026-10-07, so older than 90 days from early January 2027; daily commits |
| Packaging (Medium) | publishes packages or container images from GitHub workflows | Likely pass: `release.yml` pushes to `docker.io` and `ghcr.io` |
| Pinned-Dependencies (Medium) | actions pinned by SHA (a tag backed by an immutable release counts), Dockerfile `FROM` by digest, scripts pinned | Partial: Dockerfiles pin distroless by digest. Actions use **major tags** by ADR 0061/0082 (e.g. `actions/checkout@v7`), and the repo's `sha_pinning_required` is false. Expect deductions per unpinned action |
| SAST (Medium) | CodeQL or another known SAST tool on recent PRs, or `github/codeql-action` in a workflow | Fail: no code scanning analyses (`code-scanning/alerts` → "no analysis found"). `go vet`, govulncheck and Trivy run but are not detected as SAST |
| SBOM (Medium) | 5 for an SBOM anywhere, 5 more for an SBOM as a release asset with recognised naming | Likely pass: each release ships `gcpemu-*.spdx.json` |
| Security-Policy (Medium) | SECURITY.md with a contact (6), text beyond links (3), disclosure timeline numbers (1) | Fail: no SECURITY.md. Private vulnerability reporting is enabled but is not what the check reads |
| Signed-Releases (High) | `.sig`/`.sigstore`/`.sigstore.json`/… assets = 8; an `.intoto.jsonl` provenance asset = 10 | Likely 8: `SHA256SUMS.sigstore.json` is a release asset. SLSA provenance goes to GitHub attestations (`actions/attest-build-provenance`), not to an `.intoto.jsonl` release asset, so the check may not see it |
| Token-Permissions (High) | read-only top-level `permissions` in every workflow; write only per job | Partial: `release.yml`, `scan.yml`, `playwright-cache.yml` and `playwright-action.yml` set top-level permissions. **`ci.yml` has no top-level `permissions`** and only 8 of its 21 jobs declare their own. The repo default token is `read`, but the check cannot read that setting |
| Vulnerabilities (High) | no open OSV vulnerabilities in dependencies | Unknown until a run. The weekly `scan.yml` govulncheck/Trivy rolling issues are the in-repo proxy |
| Webhooks (Critical) | webhooks have secrets | Not checked: needs the `admin:repo_hook` scope |

## 5. OpenSSF Best Practices badge (bestpractices.dev)

Source: [criteria, passing level](https://www.bestpractices.dev/en/criteria/0). The project self-certifies at bestpractices.dev. A passing badge also raises the Scorecard CII-Best-Practices check to 5/10. The criteria below are the passing-level ones, assessed against the repo.

| Criterion (MUST unless noted) | gcpemu today |
| --- | --- |
| `description_good`, `interact`: the site says what it does, how to get it, how to give feedback and contribute | Partial: the README says what it does and how to install it. Nothing says how to contribute or give feedback |
| `contribution`, `contribution_requirements` (SHOULD): contribution process and standards stated | **Gap**: no CONTRIBUTING |
| `floss_license`, `floss_license_osi`, `license_location` | Met: Apache-2.0 in the root |
| `documentation_basics`, `documentation_interface` | Met: README, SRS, `docs/` |
| `sites_https` | Met: github.com |
| `discussion`: searchable, URL-linkable, open channel without a proprietary client | Met by GitHub Issues. Discussions would strengthen it |
| `english` (SHOULD), `maintained` | Met |
| `repo_public`, `repo_track`, `repo_interim`, `version_unique`, `version_semver`, `version_tags` | Met: public git, `vX.Y.Z` tags |
| `release_notes`: human-readable notes per release | Met: `docs/releases/vX.Y.Z.md` feeds the GitHub release |
| `release_notes_vulns`: fixed public CVEs listed | Process not stated anywhere |
| `report_process`, `report_tracker`, `report_archive` | Met: GitHub Issues |
| `report_responses`, `enhancement_responses` (SHOULD): most reports acknowledged | No external reports yet |
| `vulnerability_report_process`: vulnerability reporting published on the project site | **Gap**: private reporting is on, but no document points to it |
| `vulnerability_report_private`: instructions for private reports | **Gap**: same |
| `vulnerability_report_response`: ≤14 days to first response | No stated commitment |
| `build`, `build_common_tools`, `build_floss_tools` | Met: Go + `just` |
| `test`, `test_invocation` (SHOULD), `test_continuous_integration` (SUGGESTED) | Met: `go test`, `just`, CI |
| `test_policy`, `tests_are_added`: a policy to add tests for new functionality, followed | Practice is visible in PRs. **No written policy** (it would live in CONTRIBUTING) |
| `warnings`, `warnings_fixed` | Met: `go vet` and `devtool vet` in CI |
| `know_secure_design`, `know_common_errors` | Self-attested |
| crypto criteria (`crypto_published`, `crypto_keylength`, `crypto_random`, …) | To self-assess: the local CA, V4 signing and OAuth2 tokens use the Go standard library |
| `delivery_mitm`, `delivery_unsigned` | Met: HTTPS downloads, cosign-signed SHA256SUMS that setup-gcpemu verifies |
| `vulnerabilities_fixed_60_days` | Process in place: govulncheck gates release and PRs, plus the weekly scan (ADR 0090) |
| `no_leaked_credentials` | Secret scanning and push protection are **disabled** on the repo, so there is no GitHub-side check |
| `static_analysis`, `static_analysis_often` (SUGGESTED) | Arguably met by `go vet` + govulncheck. A security-rule SAST (CodeQL, gosec) would settle `static_analysis_common_vulnerabilities` |
| `dynamic_analysis` (SUGGESTED) | e2e and race runs exist. No fuzzing |

## 6. GitHub Marketplace listing for `setup-gcpemu`

Source: [Publishing actions in GitHub Marketplace](https://docs.github.com/en/actions/how-tos/create-and-publish-actions/publish-in-github-marketplace), [Metadata syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax).

- The repository must be public and have **exactly one `action.yml`/`action.yaml` at the root**. Actions in subdirectories work with `uses:` but **are not listed** on Marketplace.
- The repository should contain only the action's metadata, code and the files it needs.
- `name` must be unique. It may not match an existing Marketplace action, a user or organization name (unless that owner is the publisher), a Marketplace category, or a reserved GitHub feature name.
- `name` and `description` are required. `author` is optional. `branding` (a Feather icon and a colour from a fixed list) decorates the Marketplace badge.
- The publisher accepts the Marketplace Developer Agreement (an organization owner, for an organization repository) and has 2FA enabled. A release is published with a primary category and an optional second one. Listing is immediate, with no GitHub review.

**gcpemu today:** `setup-gcpemu/action.yml` sits in a subdirectory of the main repository, which has no root `action.yml`. It cannot be listed as things stand. Its metadata (name `setup-gcpemu`, description, `author`, `branding: cloud/blue`, `node24`, committed `dist/`) already meets the field requirements. Listing needs a separate repository whose root is the action, which the map's "Not yet specified" already notes. Users currently pin `linuxuser586/gcpemu/setup-gcpemu@vX`, and the release workflow force-moves that major tag. The repo has **immutable releases disabled**. A tag that moves is incompatible with an immutable-release tag, which is the property Scorecard credits for pinning by tag.

## 7. gcpemu as it is now (2026-12-04)

| Item | State | Source |
| --- | --- | --- |
| Description | "Google Cloud Platform Emulator" | `gh api repos/linuxuser586/gcpemu` |
| Homepage | none | same |
| Topics | none | same |
| Social preview | not custom (GitHub default card) | ticket; no API field |
| Stars / forks | 0 / 0 | same |
| Discussions, wiki, Pages | off, off, off | same |
| Community profile | **42%**: LICENSE + README only. Its `documentation` field points to `…/tree/master/docs`, but the default branch is `main` | `/community/profile` |
| CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, SUPPORT, CODEOWNERS, FUNDING, issue forms, PR template | none of them, anywhere | repo tree |
| Labels | `good first issue` and `help wanted` exist, **0 open issues** carry either. Triage labels in use | `gh issue list` |
| Private vulnerability reporting | enabled | `/private-vulnerability-reporting` |
| Dependabot alerts / security updates | on / off | `/vulnerability-alerts` 204; `security_and_analysis` |
| Secret scanning, push protection | disabled | `security_and_analysis` |
| Code scanning | none | `/code-scanning/alerts` 404 |
| Ruleset `main` | no deletion, no force push, PR required (0 approvals), `ci-ok` required, Admin bypass always. No classic branch protection | `/rulesets/24678742` |
| Actions policy | all actions allowed; SHA pinning not required; default token `read`; Actions can't approve PRs | `/actions/permissions*` |
| Immutable releases | disabled | `/immutable-releases` |
| Releases | 3+ releases (v0.16–v0.18), each with 6 binaries, 6 SPDX SBOMs, SHA256SUMS + `.sigstore.json`; build provenance + SBOM attestations; cosign-signed images on docker.io and ghcr.io | `release.yml`, `/releases` |
| README | 147 KB (under the 500 KiB cap); no badges; `## Development` comes before `## Quick start` | `README.md` |
| Scorecard / Best Practices | neither exists | api.scorecard.dev 404; no bestpractices.dev entry found |

## 8. Gap list against linuxuser586/gcpemu

Facts only, grouped by what they affect. The ticket that decides each is in brackets.

**Discoverability (users)**
1. No topics. Search without `in:readme` matches only name, description and topics, so the description and topics are the whole search surface. [#1292 discoverability]
2. The description "Google Cloud Platform Emulator" names none of the Products (Cloud Storage, Pub/Sub, Cloud SQL, GKE, …) or tools (gcloud, OpenTofu) that users search for. [#1292]
3. No homepage URL. [docs-site ticket]
4. No custom social preview: shared links show the owner avatar. [waits on the name/logo decision]
5. The README is long, has no badges, and puts `Development` above `Quick start`. [docs-site ticket]
6. `setup-gcpemu` cannot be listed on Marketplace while it lives in a subdirectory. Listing needs a root-`action.yml` repository. [repo-home / distribution]
7. No `good first issue` / `help wanted` issues open, so `good-first-issues:>n` search and GitHub's surfacing find nothing. [#1299]

**Community profile (42%)**
8. No CONTRIBUTING (this also blocks Best Practices `contribution`, `test_policy` and `interact`). [#1299]
9. No CODE_OF_CONDUCT. [#1300]
10. No issue templates or forms, and no `config.yml` chooser. [#1299]
11. No PR template. [#1299]
12. No SECURITY.md. Private reporting is on but undocumented, which fails Scorecard Security-Policy and Best Practices `vulnerability_report_*`. [#1300]
13. No SUPPORT.md and no Discussions, so users have no channel for questions other than issues. [#1299]
14. No CODEOWNERS. [#1300]
15. No FUNDING.yml. Sponsorship is out of scope beyond a yes/no on the file. [#1300]
16. The community profile's `documentation` link points at `tree/master/docs`, a branch that does not exist. Where it gets that value is not documented.

**Supply-chain signals (Scorecard / Best Practices)**
17. No published Scorecard result and no badge (no scorecard-action workflow). [#1300]
18. No bestpractices.dev entry. [#1300]
19. Branch protection stalls at Scorecard tier 1: 0 required approvals and an always-on Admin bypass. The required `ci-ok` check is not credited until tier 2 is met. With a single maintainer, required reviews conflict with merging their own PRs. [#1300 governance]
20. Code-Review and Contributors checks will score low because there is one human committer. Only more maintainers change this. [#1300]
21. Actions are pinned to major tags (ADR 0061/0082), not SHAs, which costs Pinned-Dependencies points. The decision is recorded in ADR 0082 and would need revisiting. [#1300]
22. `ci.yml` has no top-level `permissions:` block (13 of 21 jobs inherit the repo default) and loses Token-Permissions points. [#1300]
23. No SAST in Scorecard's sense: no CodeQL or code scanning. [#1300]
24. No Go fuzz tests. [#1300]
25. Provenance is a GitHub attestation rather than an `.intoto.jsonl` release asset, so Signed-Releases likely scores 8, not 10. [#1300]
26. Secret scanning and push protection are disabled, and Dependabot security updates are off (Renovate's `vulnerabilityAlerts` covers updates). [#1300]
27. Immutable releases are disabled. The release workflow force-moves the `vX` major tag that setup-gcpemu users pin. [#1300 / repo-home]

**Already met** (no action needed): Apache-2.0 LICENSE at root; README; Renovate; CI on every PR; cosign-signed SHA256SUMS and images; per-binary SPDX SBOMs as release assets; SLSA build provenance and SBOM attestations; image provenance `mode=max`; digest-pinned base images; no dangerous workflow triggers; `permissions: {}` in `release.yml` and `scan.yml`; govulncheck gating releases; weekly Trivy and govulncheck scans; human-written release notes; SemVer tags; private vulnerability reporting enabled; repo default token read-only.
