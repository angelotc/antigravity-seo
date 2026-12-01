---
name: seo-programmatic
description: Programmatic SEO page generation with doorway-page and Scaled Content Abuse quality gates, template design, and internal linking patterns. Use when creating pages at scale from structured data.
---

# Programmatic SEO

Generating pages from structured datasets is sustainable only when every URL delivers distinct, verifiable utility. Google's **Scaled Content Abuse**, **Doorway Pages**, and **Site Reputation Abuse** policies are the primary failure modes.

- **Policy reference**: `skills/seo/references/qrg-and-spam-policies.md`
- **Schema reference**: `skills/seo/references/schema-status.md`
- **Authenticity audit**: `seo-deslop`

---

## 1. Quality Gates (Hard Rules)

- **Scaled Content Abuse Gate**: Method-agnostic rule — AI or database templating is permitted only when each page provides unique, real user value across both organic Search and AI Overviews / AI Mode. Reject thin keyword/city swaps where sibling pages share identical boilerplate copy with only entity tokens replaced.
- **Site Reputation Abuse Gate**: Only launch programmatic sections within the domain's core topical expertise under direct first-party editorial ownership — never bolt on unrelated third-party/white-label directories to ride domain authority.
- **30-Page Review Checkpoint**: Stop after 30 generated URLs and audit siblings for duplication and `seo-engine deslop` authenticity; expand data differentiation before generating more.
- **50-Page Hard Stop**: Do not scale past 50 pages until every template variant passes the uniqueness bar and `--fail-on` engine gates below.
- **Uniqueness Bar Per URL**:
  1. Distinct underlying structured data (live pricing, inventory, specifications, local proof, or computed benchmarks).
  2. Non-interpolated contextual summary (not the exact same sentence template with one noun swapped).
  3. At least one unique decision element no sibling page has (custom table, chart, local case/review subset, or interactive filter/calculation).

---

## 2. Page Template Architecture

1. **Direct Answer Block First** (40–80 words answering the specific entity's core intent cleanly).
2. **Unique Structured Data Module** (comparison table, spec matrix, pricing breakdown, or localized availability).
3. **Supporting Context** (`200+` words grounded in verifiable facts, constraints, and primary-source links).
4. **Active JSON-LD Schema** matching the page type (validated against `skills/seo/references/schema-status.md` — never emit deprecated types).
5. **Clean Indexation**: Self-referencing canonical, crawlable raw HTML (no client-only hydration gaps), and no accidental `noindex`.

---

## 3. Automated Validation Loop (`--fail-on` Gates)

Sample 5–10 URLs across every template variant before scaling:

```bash
seo-engine page <sample-url> --fail-on warning --json
seo-engine deslop <sample-url> --fail-on warning --json
seo-engine crawl <section-url> --max-pages 100 --fail-on critical --json
seo-engine sitemap generate <section-url> --max-pages 100 --out sitemap.xml
```

- Any variant returning exit code `3` under `--fail-on`, a `content` score `< 60`, or `deslop` `authenticity_score < 70` / `slop_risk` of `high`/`critical` must be upgraded before publishing more URLs.
- Review `crawl` output specifically for duplicate titles, duplicate meta descriptions, near-duplicate body content, and orphan pages.

---

## 4. Internal Linking & Rollout Cadence

- **Hub-and-Spoke Links**: Parent hub links to every programmatic URL (via paginated or categorized HTML links); each generated page links back to its hub plus `2–5` nearest siblings sharing a meaningful facet. Verify zero orphans with `seo-engine crawl`.
- **Batched Publishing**: Ship in controlled batches (e.g., 25–50 URLs/week) and track indexation in Search Console (`seo-gsc-ops`: `seo-engine gsc inspect` and `gsc query`). If indexation drops below `50%` or URLs stall in "Crawled - currently not indexed", pause rollout and raise per-page information gain.
