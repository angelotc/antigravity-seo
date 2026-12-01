---
name: seo-gsc-ops
description: Google Search Console operational workflows — striking-distance keyword opportunities, CTR decay and AI Overview impact analysis, query cannibalization detection, and URL indexation/canonical triage using seo-engine gsc.
---

# Google Search Console (GSC) Operations

Turns first-party Google Search Console data into prioritized traffic-growth and indexation fixes using `seo-engine gsc` paired with live technical/content audits.

## Pre-Flight Authentication Check

Verify GSC credentials before running plays:

```bash
seo-engine doctor --json
```

Confirm `gsc_auth` is `ok`. If not configured, set one of:
- `GOOGLE_APPLICATION_CREDENTIALS` pointing to a Google Cloud Service Account JSON key added as a user on the Search Console property (recommended for automation), or
- `GSC_ACCESS_TOKEN` containing a valid OAuth bearer token with `webmasters.readonly` scope.

> **Property format**: Use `sc-domain:example.com` for Domain properties or `https://example.com/` (exact trailing slash) for URL-prefix properties.

---

## Play 1: Striking-Distance Quick Wins (Positions 4–15)

Find queries already earning impressions near the top of page 1 or top of page 2 where targeted on-page improvements produce fast click gains.

1. Pull query × page performance for the last 28 days:
   ```bash
   seo-engine gsc query <site-url> --dimensions query,page --limit 500 --json
   ```
2. Filter rows where:
   - `position` is between `4.0` and `15.0`
   - `impressions` are meaningful relative to the site (e.g., top quartile or `>= 200`)
   - Exclude brand navigational queries unless sitelinks/CTR are broken
3. Rank candidates by **estimated click upside**: `impressions * (target_ctr - current_ctr)` (use ~8–15% target CTR for positions 1–3, ~4–7% for positions 4–6).
4. Audit the top winning URLs against their exact target queries:
   ```bash
   seo-engine page <page-url> --keyword "<query>" --json
   ```
   Check for missing query alignment in `<title>`, `<h1>`, opening answer block, thin supporting sections, missing schema, or weak internal anchor links.

---

## Play 2: CTR Decay & AI Overview Cannibalization

Detect queries losing clicks despite holding rank — often caused by AI Overviews / AI Mode, new SERP features, or stale titles/dates. See `skills/seo/references/google-search-changelog.md`.

1. Pull two consecutive 28-day windows (accounting for GSC's 2–3 day data lag):
   ```bash
   seo-engine gsc query <site-url> --start-date <prev-start> --end-date <prev-end> --dimensions query,page --limit 500 --json
   seo-engine gsc query <site-url> --start-date <curr-start> --end-date <curr-end> --dimensions query,page --limit 500 --json
   ```
2. Join on `(query, page)` and isolate rows where:
   - `impressions` stayed flat or grew (`>= -10%`)
   - `position` remained stable (delta within `+/- 1.5`)
   - `ctr` dropped sharply (e.g., `>= 20%` relative drop)
3. Inspect the live SERP for the top affected queries with `search_web`:
   - **AI Overview / AI Mode present**: Rewrite the opening section for answer-first citability (`seo-geo`), add concrete original data/tables that invite follow-up clicks, and verify snippet/inclusion posture (`Search Console > Settings > Search generative AI`, `max-snippet`, `data-nosnippet`).
   - **No AI Overview (competitor title/rich-result shift)**: Audit competing titles/dates/rich results and refresh `<title>`, meta description, and active schema (`seo-schema`).

---

## Play 3: Keyword Cannibalization Detection

Identify non-brand queries where two or more URLs split impressions, diluting authority and causing rank oscillation.

1. Query `query,page` data:
   ```bash
   seo-engine gsc query <site-url> --dimensions query,page --limit 1000 --json
   ```
2. Group rows by `query` (excluding brand terms) and flag queries where `>= 2` distinct URLs each receive material impressions (e.g., secondary URL captures `>= 15%` of total query impressions).
3. Diagnose the competing URLs:
   ```bash
   seo-engine audit <primary-url> --json
   seo-engine audit <competing-url> --json
   ```
   Check whether canonicals conflict, intent overlaps, or internal links split anchors across both URLs.
4. Choose one resolution per cluster:
   - **Same search intent** → Consolidate content into the stronger URL and `301` redirect the weaker URL (or set canonical + update internal links).
   - **Distinct intent** (e.g., informational guide vs. commercial landing page) → Differentiate `<title>`, `<h1>`, and opening scope, and add a contextual internal link from the guide to the commercial page.

---

## Play 4: Indexation & Canonical Triage

Verify why key pages are missing from Google's index or ranked under the wrong URL.

1. Run live URL inspection:
   ```bash
   seo-engine gsc inspect <site-url> <page-url> --json
   ```
2. Check critical fields in the response:
   - `verdict` (`PASS`, `PARTIAL`, `FAIL`, `NEUTRAL`) and `coverage_state`
   - `robots_txt_state` and `page_fetch_state` (crawl or server blockers)
   - `indexing_state` (unexpected `noindex`)
   - `google_canonical` vs. `user_canonical` (flag any mismatch — Google overrode your canonical)
   - `last_crawl_time` (stale crawl signals low priority or weak internal linking)
3. Cross-verify live HTTP headers and HTML signals:
   ```bash
   seo-engine headers <page-url> --json
   seo-engine audit <page-url> --json
   ```
   Match HTTP status, redirect chains, `X-Robots-Tag`, HTTP `Link` canonical header, and `<link rel="canonical">` against what GSC saw. If a page is "Crawled - currently not indexed", run `seo-deslop` (`seo-engine deslop <page-url> --json`) to evaluate content uniqueness and information gain.

---

## Output Contract

Deliver a **Prioritized GSC Action Table** sorted by estimated click upside (Plays 1–3) or indexation severity (Play 4):

| Priority | Play | Query / URL | Signal (Pos / Impr / CTR or Coverage) | Root Cause | Concrete Fix | Est. Impact |
|---|---|---|---|---|---|---|
| P0 | Indexation | `/pricing` | `google_canonical != user_canonical` | Trailing-slash redirect + mismatch | Align canonical & 301 rule | Restores primary landing URL |
| P1 | Striking Distance | `"widget pricing"` → `/plans` | Pos 6.4, 4,200 impr, 1.9% CTR | Weak H1 + no comparison table | Add comparison table + title alignment | +180–260 clicks/mo |
