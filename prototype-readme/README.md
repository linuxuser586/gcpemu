# PROTOTYPE: README shape variants (throwaway)

Branch `prototype/readme-shape`, for the wayfinder ticket "User-first README shape" (#1301). It is never merged.

**Question:** what should a user-first README look like for a developer arriving from search?

Three structurally different variants, each rendered by GitHub the way the real README would be. Each has a ← / → switcher line at the top.

| Variant | Shape | Primary affordance | Length |
| --- | --- | --- | --- |
| [A — Landing page](A-landing-page.md) | Centred hero, badges, "why" comparison table, 3-way quick start, Product table with guide links | Comparing and trying it | ~90 lines |
| [B — Task-first recipes](B-task-first.md) | "What do you want to do?" jump list, a 3–5 line recipe per job | Getting one job done | ~95 lines |
| [C — Thin pointer](C-thin-pointer.md) | Pitch, one command, one-line Product list, everything else on groundfog.dev | Leaving for the docs site | ~30 lines |

Content facts come from the current README at `main` (790c6f5): Products from the Status table, ports from the Container image section, the Action inputs from GitHub Actions. Names and URLs use the decided `groundfog` / `groundfog-dev` / `groundfog.dev`. Docs-site paths are placeholders.

Today's README (2014 lines, 147 KB, Development above Quick start) is the baseline. Whichever shape wins, the operational detail moves to the docs site.
