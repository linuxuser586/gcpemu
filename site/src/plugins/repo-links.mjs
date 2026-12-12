// A Sätteri hast plugin for the Markdown the site reads from the rest of
// the repository, such as the release notes in docs/releases/ and the
// community files at the root: a relative link there names a file in the
// repository (../product-images.md), which the site doesn't serve, so it
// becomes a link to that file on GitHub, unless the site renders that file
// itself, as it does the community files. The H1 is dropped, since the page
// shows it as its title. Pages under site/ are left alone.
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..')
const siteDir = path.join(repoRoot, 'site') + path.sep
const blob = 'https://github.com/groundfog-dev/groundfog/blob/main/'

// The repository files the site renders, by path from the root (see the
// community collection in src/content.config.ts).
/** @type {Record<string, string>} */
const rendered = {
  'CONTRIBUTING.md': '/project/contributing/',
  'GOVERNANCE.md': '/project/governance/',
  'MAINTAINERS.md': '/project/maintainers/',
  'SECURITY.md': '/project/security/',
  'SUPPORT.md': '/project/support/',
  'CODE_OF_CONDUCT.md': '/project/code-of-conduct/',
}

/**
 * The URL a link in the repository file `from` should have on the site.
 * @param {string} from @param {string} url
 */
export function siteURL(from, url) {
  if (/^[a-z][a-z0-9+.-]*:/i.test(url) || url.startsWith('/')) return url
  // A fragment on the same page: starlight-links-validator knows only the
  // docs collection's headings, so it gets the page's own path, which its
  // config excludes.
  if (url.startsWith('#')) url = path.basename(from) + url
  const [target, hash] = url.split('#')
  const rel = path
    .relative(repoRoot, path.resolve(path.dirname(from), target))
    .split(path.sep)
    .join('/')
  return (rendered[rel] ?? blob + rel) + (hash ? '#' + hash : '')
}

/** @param {{ fileURL?: URL }} ctx */
export function repoLinks({ fileURL }) {
  if (!fileURL) return null
  const from = fileURLToPath(fileURL)
  if (from.startsWith(siteDir) || !from.startsWith(repoRoot + path.sep)) return null
  return {
    name: 'groundfog-repo-links',
    element: {
      filter: ['a', 'h1'],
      /** @param {any} node @param {any} ctx */
      visit(node, ctx) {
        if (node.tagName === 'h1') {
          ctx.removeNode(node)
          return
        }
        const href = node.properties?.href
        if (typeof href === 'string' && href) {
          const to = siteURL(from, href)
          if (to !== href) ctx.setProperty(node, 'href', to)
        }
      },
    },
  }
}

/**
 * The Astro integration that adds repoLinks to the Markdown processor, as
 * starlight-links-validator adds its own.
 * @returns {import('astro').AstroIntegration}
 */
export function repoLinksIntegration() {
  return {
    name: 'groundfog-repo-links',
    hooks: {
      'astro:config:setup': ({ config }) => {
        const processor = /** @type {any} */ (config.markdown.processor)
        if (processor?.name !== 'satteri' || !Array.isArray(processor.options?.hastPlugins)) {
          throw new Error('groundfog-repo-links needs the Sätteri Markdown processor')
        }
        processor.options.hastPlugins.unshift(repoLinks)
      },
    },
  }
}
