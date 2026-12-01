---
name: seo-technical
description: Specialist skill for technical SEO, Core Web Vitals, HTTP headers, canonical tags, URL structure, SPA/JS rendering diffs, and crawlability.
---

# Technical SEO Specialist Skill

Focuses strictly on technical infrastructure, crawlability, indexability, rendering parity, and Core Web Vitals performance.

- **Ecosystem baseline**: `skills/seo/references/google-search-changelog.md`
- **Engine rules**: `seo-engine rules --json`

---

## Core Directives

1. **Canonical Header & Tag Alignment**:
   - Inspect both the HTTP `Link: <...>; rel="canonical"` header (`seo-engine headers <url> --json`) and `<link rel="canonical">` (`seo-engine audit <url> --json`).
   - If both exist, they **must match identically**. Resolve trailing-slash, protocol, or `www` drift at the edge so every canonical is absolute and self-referencing (unless intentionally consolidating duplicates).

2. **Redirect & Crawl Hygiene**:
   - Run site-wide crawl checks:
     ```bash
     seo-engine crawl <url> --max-pages 100 --json
     ```
   - Eliminate 2+ hop redirect chains (consolidate `http → https` and `non-www → www` into a single `301`/`308` hop), internal links hitting redirects, broken internal links, canonical targets returning 4xx/`noindex`, and non-reciprocal `hreflang`.

3. **Core Web Vitals Thresholds (2026 Baseline)**:
   - **LCP (Largest Contentful Paint)**: Good `<= 2.5s` | Needs Improvement `2.5s – 4.0s` | Poor `> 4.0s`
   - **INP (Interaction to Next Paint)**: Good `<= 200ms` | Needs Improvement `200ms – 500ms` | Poor `> 500ms`
   - **CLS (Cumulative Layout Shift)**: Good `<= 0.1` | Needs Improvement `0.1 – 0.25` | Poor `> 0.25`
   - *Note*: FID was deprecated and removed in September 2024 — never reference or report FID.
   - Measure field + lab CWV when `GOOGLE_API_KEY` is configured:
     ```bash
     seo-engine psi <url> --strategy mobile --json   # lab + CrUX field CWV
     seo-engine crux <url> --history --json          # 25-week p75 trends
     ```
     Without a key, diagnose from lab proxies: TTFB (`seo-engine headers`) and image dimensions/lazy-loading (`seo-engine images`).

4. **Security & Protocol Headers**:
   - Enforce `Strict-Transport-Security: max-age=31536000; includeSubDomains`.
   - Ensure `X-Content-Type-Options: nosniff`.

5. **Google Search Console First-Party Verification**:
   - Confirm Google's live indexation verdict, crawl timestamp, and Google-selected canonical:
     ```bash
     seo-engine gsc inspect <site-url> <page-url> --json
     ```
   - For multi-URL triage, CTR decay, or query cannibalization, hand off to **`seo-gsc-ops`**.

---

## Raw HTML vs. Rendered DOM (SPA / JS) Diff Protocol

`seo-engine` fetches raw server HTML (matching the first wave of crawling and non-JS AI fetchers). For React, Next.js, Vue, Angular, or hydrated SPAs, run this diff whenever copy, links, or metadata look missing or inconsistent:

1. **Capture Raw HTML Signals**:
   ```bash
   seo-engine page <url> --json
   ```
   Record raw `title`, `meta_description`, `canonical`, `h1`, `word_count`, internal link count, and JSON-LD schema types.
2. **Capture Rendered DOM Signals**:
   Inspect the post-hydration DOM in a headless/real browser (or via `read_url_content` / browser tools) and extract the same seven fields plus `meta[name="robots"]`.
3. **Diff & Triage High-Risk Gaps**:
   - **Empty shell / hydration gap**: Raw HTML has near-zero `word_count` or missing `<h1>` while rendered DOM has full content → move primary copy to SSR/SSG/ISR; non-JS AI crawlers and fast indexers miss client-only text.
   - **JS-injected or mutated `<link rel="canonical">` / `noindex`**: Raw HTML omits or contradicts the hydrated canonical or robots directive → **CRITICAL** (Googlebot may act on the initial HTML `noindex` before executing JS, or flip-flop canonicals). Render both directives server-side.
   - **Client-only navigation links (`onClick` / missing `href`)**: Links absent from raw `<a href="...">` hurt crawl discovery → use real semantic `<a href>` elements in SSR output.
   - **Lazy-rendered below-the-fold content**: Primary copy, reviews, or tables only mounted on scroll/click events are invisible to search crawlers → render essential text in initial DOM and use CSS/progressive enhancement for toggles.

---

## CI / Release Gating (`--fail-on`)

Enforce zero technical regressions in CI pipelines (returns exit code `3` when findings meet or exceed the threshold):

```bash
seo-engine crawl <site-url> --max-pages 100 --fail-on critical --json
seo-engine page <url> --fail-on warning --json
seo-engine drift compare <url> --fail-on change --json
```
