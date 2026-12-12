import { defineCollection } from 'astro:content'
import { glob } from 'astro/loaders'
import { docsLoader } from '@astrojs/starlight/loaders'
import { docsSchema } from '@astrojs/starlight/schema'

export const collections = {
  docs: defineCollection({ loader: docsLoader(), schema: docsSchema() }),
  // The release notes stay in docs/releases/ (#1302) and are read from
  // there at build time; src/pages/releases/ renders them. TEMPLATE.md is
  // not a release.
  releases: defineCollection({
    loader: glob({
      pattern: 'v*.md',
      base: '../docs/releases',
      generateId: ({ entry }) => entry.replace(/\.md$/, ''),
    }),
  }),
  // The community files stay at the repository root, where GitHub shows
  // them, and are read from there at build time; src/pages/project/
  // renders them at /project/<id>/, and src/plugins/repo-links.mjs points
  // links to them there.
  community: defineCollection({
    loader: glob({
      pattern: ['CONTRIBUTING.md', 'GOVERNANCE.md', 'MAINTAINERS.md', 'SECURITY.md', 'SUPPORT.md', 'CODE_OF_CONDUCT.md'],
      base: '..',
      generateId: ({ entry }) => entry.replace(/\.md$/, '').toLowerCase().replaceAll('_', '-'),
    }),
  }),
}
