import { getCollection, type CollectionEntry } from 'astro:content'

export type Release = CollectionEntry<'releases'>

// The version's numbers, for sorting newest first: v0.19.2 before v0.9.0.
function numbers(id: string): number[] {
  return id.replace(/^v/, '').split(/[.-]/).map((n) => Number.parseInt(n, 10) || 0)
}

export async function releases(): Promise<Release[]> {
  const all = await getCollection('releases')
  return all.sort((a, b) => {
    const x = numbers(a.id)
    const y = numbers(b.id)
    for (let i = 0; i < Math.max(x.length, y.length); i++) {
      const d = (y[i] ?? 0) - (x[i] ?? 0)
      if (d !== 0) return d
    }
    return 0
  })
}

// The project was gcpemu up to v0.19.2 (ADR 0104).
export function productName(r: Release): string {
  const [major = 0, minor = 0] = numbers(r.id)
  return major > 0 || minor >= 20 ? 'groundfog' : 'gcpemu'
}

// The first sentence of a release's notes, as its summary on the index.
export function summary(r: Release): string {
  const para = (r.body ?? '').trim().split(/\n\s*\n/)[0] ?? ''
  const text = para
    .replace(/\s+/g, ' ')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/[*_`]/g, '')
  if (text.startsWith('#')) return ''
  const end = text.search(/[.!?](\s|$)/)
  return end < 0 ? text : text.slice(0, end + 1)
}
