---
title: Cloud CDN emulator
description: groundfog emulates Cloud CDN in its load balancer, with cache modes, keys, TTLs, revalidation, signed URLs and cookies, invalidation and compression.
---

groundfog's `cdn` Service adds Cloud CDN's HTTP cache to the
[load balancer's](/guides/products/load-balancing/) L7 proxy, for backend services and backend
buckets with `enableCdn`.

## What works

- Cache modes, cache keys, TTLs, revalidation and negative caching
- Signed URLs and signed cookies
- Invalidation (`urlMaps.invalidateCache`)
- An LRU disk cache, sized by `cdnCacheSize` (default 1 GiB)
- `compressionMode: AUTOMATIC`, serving `br` or `gzip`, preferring `br`, for GCP's compressible
  types between 1 KiB and 10 MiB

| Fidelity | Behaviour |
| --- | --- |
| Real | HTTP cache |
| Faithful | Cache modes, keys, TTLs, invalidation, signed URLs |
| Recorded | Edge locations, cache fill between PoPs |

[Fidelity](/concepts/fidelity/) explains the levels. Responses carry `X-Cache-Status` (`hit` or
`miss`). The Web console's Cloud CDN view lists each origin's cached entries and hit ratio, and
purges them ([Web console](/guides/running/web-console/)).
