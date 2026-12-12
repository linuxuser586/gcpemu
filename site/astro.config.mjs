// @ts-check
// The groundfog.dev docs site (#1302, #1326): Astro Starlight, built by the
// site workflow at each release tag and served by GitHub Pages.
import { defineConfig, passthroughImageService } from 'astro/config'
import starlight from '@astrojs/starlight'
import starlightLinksValidator from 'starlight-links-validator'
import { repoLinksIntegration } from './src/plugins/repo-links.mjs'

// groundfog.dev is the Go module path (#1298): `go get groundfog.dev/<pkg>`
// fetches https://groundfog.dev/<pkg>?go-get=1 and reads this tag. Pages
// serves the 404 page for every path without a file, so every page, the
// root and the 404 page included, carries it. internal/devtool's
// TestSiteServesGoImport checks it is here, and the site workflow's verify
// job checks what is deployed.
const goImport = {
  tag: 'meta',
  attrs: {
    name: 'go-import',
    content: 'groundfog.dev git https://github.com/groundfog-dev/groundfog',
  },
}

// The community files at the repository root that src/pages/project/
// renders (the community collection in src/content.config.ts).
const community = [
  ['Contributing', '/project/contributing/'],
  ['Governance', '/project/governance/'],
  ['Maintainers', '/project/maintainers/'],
  ['Security policy', '/project/security/'],
  ['Getting help', '/project/support/'],
  ['Code of conduct', '/project/code-of-conduct/'],
]

export default defineConfig({
  site: 'https://groundfog.dev',
  // No raster images to optimise, and sharp's libvips is LGPL-3.0
  // (pnpm-workspace.yaml leaves it out).
  image: { service: passthroughImageService() },
  // The release notes (docs/releases/), the community files and the brand
  // assets (docs/brand/) are read from the rest of the repository.
  vite: { server: { fs: { allow: ['..'] } } },
  integrations: [
    repoLinksIntegration(),
    starlight({
      title: 'groundfog',
      description:
        'A local emulator for Google Cloud: run the OpenTofu modules, client SDKs and application code that target GCP on a workstation or in CI.',
      logo: {
        light: '../docs/brand/logo-mark.svg',
        dark: '../docs/brand/logo-mark-dark.svg',
      },
      favicon: '/favicon.svg',
      head: [
        goImport,
        { tag: 'link', attrs: { rel: 'icon', href: '/favicon.ico', sizes: '48x48' } },
      ],
      social: [
        { icon: 'github', label: 'GitHub', href: 'https://github.com/groundfog-dev/groundfog' },
      ],
      editLink: { baseUrl: 'https://github.com/groundfog-dev/groundfog/edit/main/site/' },
      customCss: ['./src/styles/brand.css'],
      components: { Footer: './src/components/Footer.astro' },
      plugins: [
        starlightLinksValidator({
          errorOnInvalidHashes: true,
          // Pages outside the docs collection, which the validator doesn't
          // know: the rendered release notes and community files.
          exclude: ['/releases/', '/releases/**/*', ...community.flatMap(([, link]) => [link, link + '#*'])],
        }),
      ],
      sidebar: [
        { label: 'Get started', items: [{ autogenerate: { directory: 'get-started' } }] },
        {
          label: 'Guides',
          items: [
            { label: 'Jobs', items: [{ autogenerate: { directory: 'guides/jobs' } }] },
            { label: 'Products', items: [{ autogenerate: { directory: 'guides/products' } }] },
            { label: 'Running groundfog', items: [{ autogenerate: { directory: 'guides/running' } }] },
            { label: 'Networking', items: [{ autogenerate: { directory: 'guides/networking' } }] },
            { label: 'Kubernetes', items: [{ autogenerate: { directory: 'guides/kubernetes' } }] },
          ],
        },
        { label: 'Reference', items: [{ autogenerate: { directory: 'reference' } }] },
        { label: 'Concepts', items: [{ autogenerate: { directory: 'concepts' } }] },
        {
          label: 'Project',
          items: [
            { label: 'Releases', link: '/releases/' },
            ...community.map(([label, link]) => ({ label, link })),
            'project/design-records',
            'project/acceptance-suites',
          ],
        },
      ],
    }),
  ],
})
