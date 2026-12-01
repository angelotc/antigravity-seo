---
name: seo-page
description: Deep single-page SEO analysis combining transport, technical, schema, images, content E-E-A-T, hreflang, anti-slop authenticity, and optional GSC URL inspection in one structured scorecard. Use when the user asks to analyze one specific page or URL.
---

# Deep Single-URL SEO Audit

Focuses strictly on exhaustive diagnostics for **one specific URL**. For multi-page crawls, broken link graphs, or sitemap coverage across a whole site, use `seo-audit`.

---

## Step 1: Six-Dimension Page Audit

```bash
seo-engine page <url> [--keyword "target phrase"] --json
```

| Dimension | What It Inspects |
|---|---|
| **Headers** | HTTP status, redirect chain, `X-Robots-Tag`, TTFB, HSTS, security headers |
| **Technical** | `<title>` & meta description lengths, canonical URL, viewport, `<h1>`, internal/external link balance |
| **Schema** | JSON-LD validity, required properties per type, retired/deprecated types (`skills/seo/references/schema-status.md`) |
| **Images** | Alt-text coverage, explicit `width`/`height` (CLS), modern formats, lazy loading, inline data URIs |
| **Content** | Word count, heading hierarchy, author/date E-E-A-T signals, answer blocks (40–80 words), keyword placement |
| **Hreflang** | BCP47 codes, `x-default`, self-reference, duplicate/conflicting entries |

Add `--fail-on critical` (or `warning`) when gating a single release URL in CI (exits with code `3`).

---

## Step 2: Content Authenticity & Anti-Slop Check

```bash
seo-engine deslop <url> --json
```

Inspect `authenticity_score`, `slop_risk`, `cliche_density_per_1k`, `sentence_burstiness`, `repetition_ratio`, and `evidence_signals`. If `authenticity_score < 70` or `slop_risk` is `high`/`critical`, follow the remediation playbook in **`seo-deslop`**.

---

## Step 3: Live Google Indexation Check (When GSC Auth Is Configured)

If `seo-engine doctor --json` reports `gsc_auth: ok`, verify how Googlebot actually indexes the URL:

```bash
seo-engine gsc inspect <site-url> <url> --json
```

Compare `google_canonical` vs. `user_canonical` and check `verdict`, `coverage_state`, `robots_txt_state`, `page_fetch_state`, and `last_crawl_time`. For deeper indexation or query triage, escalate to **`seo-gsc-ops`**.

---

## Step 4: Qualitative SERP & Readability Spot-Check

- Use `read_url_content` (when available) to verify the opening paragraph answers primary search intent directly (40–80 words) and that rendered copy matches raw HTML (if JS/SPA hydration gaps are suspected, run the Raw vs. Rendered DOM protocol in **`seo-technical`**).
- If `--keyword` was provided, run `search_web` for the query to spot content or SERP-feature gaps vs. the top 3 ranking pages.

---

## Structured Output Scorecard

Present results in this fixed format:

1. **Scorecard Summary Table**: Overall `page_score`, Technical, Schema, Images, Content, Authenticity (`deslop`), and GSC Indexation Verdict (`PASS` / `FAIL` / `Not configured`).
2. **Interpretation Thresholds**:
   - `page_score < 70` → fix technical/structural blockers before investing in copy tweaks.
   - `answer_blocks == 0` → add a direct 40–80 word answer immediately under the primary heading.
   - Schema errors → shipping blockers; retired rich-result warnings (e.g., `FAQPage`) → clarify expectations without breaking valid semantics.
   - `google_canonical != user_canonical` → resolve immediately (`seo-technical` / `seo-gsc-ops`).
3. **Prioritized Fixes**: Grouped into `> [!CRITICAL]`, `> [!WARNING]`, and `> [!TIP]` with exact code/copy edits.
