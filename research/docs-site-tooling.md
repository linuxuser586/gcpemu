# Docs-site tooling for search-engine discoverability

Research for #1295 (map #1292). Facts and trade-offs only; the choice is #1302.
Gathered 2026-12-04 from each tool's official docs, GitHub Pages docs, the
analogous projects' docs repos and their live sites (HTML `<head>` inspected
with `curl`).

## Question

Which generator best serves search-engine discoverability for a Go project on
GitHub Pages (or a custom domain): Hugo + Docsy, MkDocs Material, Docusaurus
or Astro Starlight? Compared on SEO features, versioned docs, search, toolchain
weight in a repo that already has Node/pnpm for `console/`, and what
LocalStack, Testcontainers, k3s and OpenTofu do.

## gcpemu baseline

- Go `1.27.1` (`go.mod`); `console/` uses `pnpm@12.25.1`, `node >=26`
  (`console/package.json`). No Python toolchain in the repo today.
- Docs are Markdown: `README.md`, `CONTEXT.md`, the SRS, 94 ADRs in `docs/adr/`,
  `docs/release.md`, `docs/releases/`. Any of the four tools consumes Markdown;
  Docusaurus and Starlight also take MDX.

## Current state of each tool (latest release, from GitHub)

| Tool | Latest | Language / runtime | Status note |
|---|---|---|---|
| Hugo | v0.171.0 (2026-11-30) | Go binary (extended edition for Sass) | Active |
| Docsy | v0.18.1 (2026-11-01) | Hugo theme | Active; requires Hugo extended >= 0.160.1 |
| MkDocs | 1.6.1 (2024-08-30) | Python | No release in over two years |
| Material for MkDocs | 9.8.2 (2026-11-19) | Python | **End of life on May 5, 2027**; "critical maintenance" only until then |
| Zensical | v0.1.5 (2026-12-02), MIT | Rust + Python, on PyPI | Material team's "compatible successor"; 0.x |
| Docusaurus | v3.10.2 (2026-07-10) | Node / React | Active |
| Starlight | 0.43.2 (2026-11-26) | Node / Astro | Active; 0.x |

Sources: GitHub releases APIs for gohugoio/hugo, google/docsy, mkdocs/mkdocs,
squidfunk/mkdocs-material, zensical/zensical, facebook/docusaurus,
withastro/starlight; Material EOL text on
<https://squidfunk.github.io/mkdocs-material/>; Zensical languages and install on
<https://zensical.org/docs/get-started/>; Docsy prerequisites on
<https://www.docsy.dev/docs/get-started/docsy-as-module/installation-prerequisites/>.

## SEO features

| | Hugo + Docsy | MkDocs Material | Docusaurus | Starlight |
|---|---|---|---|---|
| Sitemap | Built in: "Hugo generates a sitemap.xml file in the root of the public directory" by default [1] | Built in (MkDocs core); needs `site_url` | `@docusaurus/plugin-sitemap` in `preset-classic`; drops `noindex` pages [3] | "Built-in support for generating a sitemap" once `site` is set [5] |
| Canonical URL | Theme template (Docsy head) | Emitted when `site_url` set (seen on golang.testcontainers.org) | Automatic per Markdown page [3] | Emitted (seen on starlight.astro.build) |
| Open Graph / Twitter cards | Hugo embedded `opengraph.html`, `twitter_cards.html` partials [2] | Built-in `social` plugin renders a per-page card image; labelled experimental, needs image-processing deps and `site_url` [4] | Front-matter `description` feeds `og:description`; site-wide `image` [3] | `og:*`, `twitter:card` emitted per page (seen on starlight.astro.build) |
| Structured data | Hugo embedded `schema.html` (microdata) [2] | Hand-written via theme override | JSON-LD via `headTags`; blog posts get date/author metadata [3] | JSON-LD via `head` config [6] |
| Page weight | Static HTML + small JS | Static HTML + small JS | SSG then React hydration: "Docusaurus is ultimately a single-page application" [7] | Astro "Zero JS, by default", islands [8] |

Live check of analogous sites (`curl`, 2026-12-04): docs.localstack.cloud
(Starlight) has canonical, `og:title`, `og:image`; docs.k3s.io and
opentofu.org (Docusaurus) have `og:*`, `twitter:card`, k3s also has
`og:locale:alternate` and JSON-LD; golang.testcontainers.org (Material 9.5.18,
no social plugin) has canonical but **no** `og:*` tags. All four serve a sitemap.

Trade-off: all four cover the crawl basics (static HTML, sitemap, canonical).
They differ in what is automatic: Starlight and Docusaurus emit Open Graph tags
out of the box; Hugo needs the partials wired (Docsy does); Material needs the
social plugin plus native image libraries for the same result. Docusaurus ships
the most client JS (React SPA); Astro the least.

## Versioned docs

| | Mechanism | Notes |
|---|---|---|
| Docsy | Navbar dropdown from `params.versions` pointing at URLs; "How you deploy the previous versions is up to you"; archived-version banner [9] | Kubeflow pattern: one deployed site per version |
| MkDocs Material | `mike`: each version built into a subdirectory of the `gh-pages` branch, aliases like `latest`, header selector [10] | Fits GitHub Pages branch deploys; same-page redirect is JS-only. Zensical lists mike under compatibility (getting-started page) |
| Docusaurus | Native: `docs:version X` snapshots into `versioned_docs/`, `versions.json`, `lastVersion` [11] | Docs advise "keep the number of your versions below 10" and not versioning per patch [11]. OpenTofu keeps 9 versions, each a git submodule of the main repo |
| Starlight | No native versioning in the config reference [6]; community `starlight-versions` plugin, "still in early development" [12] | Weakest here |

SEO note: multiple versions create near-duplicate pages; canonical pointing to
the latest version (or not versioning at all until a breaking v1) avoids
splitting ranking. gcpemu releases often (v0.18.0 just shipped), so a
per-minor version set grows fast.

## Search

| | Default | Alternatives |
|---|---|---|
| Docsy | Google Custom Search (needs the site indexed first) | Algolia DocSearch v3; Lunr offline; one at a time [13] |
| MkDocs Material | Built-in client-side search plugin | — |
| Docusaurus | Algolia DocSearch theme in `preset-classic` | Community local plugins (k3s uses `@easyops-cn/docusaurus-search-local`) |
| Starlight | Pagefind, zero config, built at build time [14] | Official `@astrojs/starlight-docsearch` plugin [14] |

Algolia DocSearch is free for "public technical documentation and technical
blogs", declined if "not production ready" [15]. Search choice has no direct
ranking effect; it affects on-site findability and adds a third-party
dependency (Algolia) or none (Pagefind, Lunr, Material's built-in).

## Toolchain weight in this repo

| | New toolchain in gcpemu | Fit |
|---|---|---|
| Hugo + Docsy | Hugo extended binary **plus** Go (for Hugo modules) **plus** Node LTS + `sass-embedded`, optional PostCSS [16]; or Docsy as npm `@docsy/theme` (Kubernetes does this via `themesDir = "node_modules"`) | Go already present; still needs Node and a Hugo binary pinned in CI. Most moving parts |
| MkDocs Material / Zensical | Python + pip/uv (testcontainers-go isolates it in `docs-site/requirements.txt` so it stays out of the Go module) | Only option needing Python; Material EOL May 2027 forces a migration to Zensical (0.x) |
| Docusaurus | Node + React deps; can be a pnpm workspace package next to `console/` | Reuses Node/pnpm; heavier dependency tree (React 19, MDX) |
| Starlight | Node + Astro deps; pnpm package | Reuses Node/pnpm; lighter runtime output; 0.x API |

`console/` requires Node >=26; a docs package would share that runtime but add
its own lockfile (or workspace entries) for Renovate and Trivy licence checks
to cover.

## GitHub Pages constraints

Published site <= 1 GB; deploy times out after 10 minutes; 100 GB/month soft
bandwidth; 10 builds/hour soft limit, which "does not apply if you build and
publish your site with a custom GitHub Actions workflow" [17]. Any of the four
deploys through `actions/upload-pages-artifact` + `actions/deploy-pages`
(OpenTofu does exactly this). GitHub Pages serves static files only, so
redirects (e.g. Docusaurus `plugin-client-redirects`, used by k3s) are
client-side meta/JS redirects.

## How analogous projects do it

| Project | Generator | Hosting | Versioning | Search |
|---|---|---|---|---|
| LocalStack | **Astro Starlight** (v0.42.2 on the live site) since "Docs v2"; previously Hugo + Docsy (`localstack/docs`, now archived, README: "powered by Astro Starlight") | Cloudflare in front of docs.localstack.cloud; sitemap-index + robots.txt | None visible | Pagefind |
| Testcontainers for Go | **MkDocs Material** 9.5.18; `mkdocs.yml` at repo root, Python deps in `docs-site/` | Netlify (`netlify.toml`) | None | Material built-in |
| Testcontainers for Java | MkDocs Material 8.1.3 | java.testcontainers.org | None | Material built-in |
| k3s | **Docusaurus** 3.10.2, separate `k3s-io/docs` repo; i18n en/zh/ja; blog | **GitHub Pages** (`gh-pages` branch via `peaceiris/actions-gh-pages`) on custom domain docs.k3s.io | None | Local search plugin (Algolia block commented out) |
| OpenTofu | **Docusaurus** 3.10.2, `opentofu/opentofu.org` repo; docs pulled from the main repo per release branch via submodules | **GitHub Pages** via Actions (`deploy-pages`), Cloudflare in front | Native, 9 versions (v1.6–v1.13 + main) | Algolia DocSearch |
| (Kubernetes, Go reference) | Hugo + Docsy (npm theme) | Netlify | Per-release subdomains | — |

Sources: `gh api` on each repo's config files; `curl` of each live site's HTML
and response headers, 2026-12-04.

## Trade-off summary

- **Hugo + Docsy**: single Go binary core and Go-ecosystem familiarity, strong
  embedded SEO partials; but Docsy needs Hugo extended + Go + Node + Sass, the
  heaviest stack, and versioning means deploying separate sites. LocalStack
  moved off it.
- **MkDocs Material**: the simplest authoring and solid built-in search;
  Testcontainers' choice. But it adds Python, MkDocs core has not released since
  2024-08, and Material reaches EOL on 2027-05-05; the successor Zensical is 0.x.
  OG cards need the experimental social plugin plus native image deps.
- **Docusaurus**: the most complete out of the box (sitemap, canonical, OG,
  JSON-LD hooks, native versioning, i18n, blog); reuses Node/pnpm; k3s and
  OpenTofu use it on GitHub Pages. Costs: React SPA hydration (most client JS),
  largest dependency tree, versioning that copies whole doc trees.
- **Astro Starlight**: least client JS, automatic sitemap/canonical/OG, Pagefind
  search with no external service, reuses Node/pnpm; LocalStack (the closest
  analogue: a cloud emulator) migrated to it. Costs: 0.x, no native versioning
  (early-stage community plugin).

## Sources

1. Hugo sitemap templates — <https://gohugo.io/templates/sitemap/>
2. Hugo embedded templates — <https://gohugo.io/templates/embedded/>
3. Docusaurus SEO — <https://docusaurus.io/docs/seo>
4. Material social cards — <https://squidfunk.github.io/mkdocs-material/setup/setting-up-social-cards/>
5. Starlight customization (sitemap) — <https://starlight.astro.build/guides/customization/>
6. Starlight configuration reference — <https://starlight.astro.build/reference/configuration/>
7. Docusaurus static site generation — <https://docusaurus.io/docs/advanced/ssg>
8. Why Astro — <https://docs.astro.build/en/concepts/why-astro/>
9. Docsy versioning — <https://www.docsy.dev/docs/adding-content/versioning/>
10. Material versioning (mike) — <https://squidfunk.github.io/mkdocs-material/setup/setting-up-versioning/>
11. Docusaurus versioning — <https://docusaurus.io/docs/versioning>
12. starlight-versions — <https://github.com/HiDeoo/starlight-versions>
13. Docsy search — <https://www.docsy.dev/docs/content/search/>
14. Starlight site search — <https://starlight.astro.build/guides/site-search/>
15. Algolia DocSearch eligibility — <https://docsearch.algolia.com/docs/who-can-apply>
16. Docsy prerequisites — <https://www.docsy.dev/docs/get-started/docsy-as-module/installation-prerequisites/>
17. GitHub Pages limits — <https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits>
18. Material for MkDocs home (EOL notice) — <https://squidfunk.github.io/mkdocs-material/>
19. Zensical get started — <https://zensical.org/docs/get-started/>
20. Repos: localstack/docs, testcontainers/testcontainers-go, testcontainers/testcontainers-java, k3s-io/docs, opentofu/opentofu.org, kubernetes/website
