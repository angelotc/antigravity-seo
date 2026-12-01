---
name: seo-audit
description: Full site-wide SEO audit orchestrator. Crawls the site and sitemap, samples key page templates, runs parallel subagent audits, and synthesizes a weighted health scorecard. Use when the user asks to audit an entire site or domain.
---

# Site-Wide SEO Audit (Crawl & Multi-Page Fan-Out)

Focuses strictly on **full-domain discovery, cross-page technical hygiene, and multi-template parallel sampling**. For a single URL without site-wide crawling, use `seo-page`.

---

## Phase 1: Domain Foundation (Run Directly)

```bash
seo-engine robots <domain> --json
seo-engine llms <domain> --json
```

Flag `has_global_block`, blocked `Googlebot`, unintended blocks on AI search indexers (`OAI-SearchBot`, `Claude-SearchBot`, `PerplexityBot` — see `skills/seo/references/crawlers-and-bots.md`), and missing/malformed `/llms.txt`.

---

## Phase 2: Site-Wide Crawl & Sitemap Coverage

1. **Cross-Page Crawl**:
   ```bash
   seo-engine crawl <site-root> --max-pages 100 --json
   ```
   - Inspect `issues` (sorted by severity, each with `fix` and affected URLs) for broken internal links, links to redirects, duplicate titles/descriptions/content, canonical conflicts, non-reciprocal `hreflang`, and orphan pages.
   - **Check `complete` and `notes`**: If `complete: false` (the site exceeded `--max-pages`), treat coverage-dependent checks like orphan detection as partial — note the cap explicitly in the report or re-run with a higher `--max-pages`.
   - **CI Gating**: Add `--fail-on critical` (or `--fail-on warning`) to return exit code `3` when findings meet the severity threshold.

2. **XML Sitemap Validation**:
   ```bash
   seo-engine sitemap <site-root> --limit 20 --max-sitemaps 50 --json
   ```
   - Auto-discovers sitemaps and follows sitemap indexes; `sample_urls` is spread evenly across child sitemaps (`--limit` max `100`).
   - Flag `broken_urls` (4xx/5xx) and `redirecting_urls` (3xx in sitemaps waste crawl budget).
   - **Check `complete: false`**: If the sitemap index has more child sitemaps than `--max-sitemaps`, raise `--max-sitemaps` or disclose that the sitemap view is partial.

---

## Phase 3: Template Sampling & Parallel Subagent Fan-Out

1. From `sample_urls` and crawl discoveries, pick **6–10 representative URLs** spanning every distinct page template (homepage, category/hub, detail/product/article, local/landing page).
2. Fan out in parallel using `invoke_subagent` (`Model: "flash_lite"` or `"flash"` for high-speed execution). Each subagent runs:
   ```bash
   seo-engine page <url> --json
   seo-engine deslop <url> --json
   ```
3. Reserve reasoning/pro models for cross-template synthesis and root-cause prioritization.

---

## Phase 4: Template vs. Page Triage & Deliverable

Synthesize findings into a structured Markdown Artifact (or client PDF):

1. **Weighted Site Health Score**: Average sampled `page_score` values weighted by template impact (homepage `×3`, category/hubs `×2`, detail/article pages `×1`).
2. **Template-Level vs. Page-Level Triage**:
   - **Template bugs** (recurring across `>= 2` pages of the same layout, e.g., missing H1, broken canonical tag, deprecated schema, low `authenticity_score` boilerplate) → fix once in the shared template/layout.
   - **Page-level bugs** (isolated to a single URL, e.g., thin copy, bad image alt, specific 404 link) → route to content owners.
3. **Prioritized Action Plan**:
   - `> [!CRITICAL]` Crawl/indexation blockers (`noindex`, 4xx/5xx, canonical loops, robots blocks).
   - `> [!WARNING]` Performance/TTFB, schema deprecations, redirect chains, duplicate templates, elevated `slop_risk`.
   - `> [!TIP]` GEO citability, internal linking improvements, E-E-A-T upgrades.
4. **Mermaid Architecture Diagram**: Map homepage → hubs → detail templates with per-node health status.
5. **Follow-Up Tracks**:
   - Pair crawl findings with real search impressions, CTR decay, and canonical overrides via **`seo-gsc-ops`**.
   - Escalate low-authenticity or templated content clusters to **`seo-deslop`** (and **`seo-programmatic`** if database-generated).
   - Render a standalone client deliverable when requested:
     ```bash
     seo-engine report <site-root> --pdf --out seo-audit-report.pdf
     ```
