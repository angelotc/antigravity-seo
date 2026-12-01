---
name: seo-ecosystem-sync
description: Research official Google Search, AI Search, Schema.org, and crawler ecosystem changes, diff them against skills/seo/references/ and seo-engine rules --json, and propagate cited updates across skills and engine rules.
---

# SEO Ecosystem Sync & Rule Refresh

Keeps this suite's reference docs, specialist skills, and Go engine rule catalog aligned with verified official search ecosystem changes — never SEO rumor blogs.

## Primary Reference Targets
- Reference docs: `skills/seo/references/google-search-changelog.md`, `skills/seo/references/schema-status.md`, `skills/seo/references/crawlers-and-bots.md`, `skills/seo/references/qrg-and-spam-policies.md`
- Engine rule catalog: `seo-engine rules --json` (`internal/rules/catalog.json`)

---

## Stage 1: Baseline & Targeted Research (Evidence-Gated)

1. **Read current baselines**:
   - Inspect `Last verified` dates in every file under `skills/seo/references/*.md`.
   - Export the active engine catalog:
     ```bash
     seo-engine rules --json
     ```
2. **Query official primary sources via `search_web`**:
   - Google Search Central documentation changelog & blog (`developers.google.com/search`)
   - Google Search Status Dashboard (`status.search.google.com`) for core/spam/ranking updates
   - Google Search Gallery & Structured Data deprecations (`developers.google.com/search/docs/appearance/structured-data/search-gallery`)
   - Schema.org releases (`schema.org/docs/releases.html`)
   - Crawler & AI bot documentation: Google Crawlers Overview, OpenAI (`platform.openai.com/docs/bots`), Anthropic crawler docs, Perplexity bot docs, Apple (`Applebot` / `Applebot-Extended`)
   - Core Web Vitals thresholds & metrics (`web.dev/articles/vitals`)
   - Google Search Spam Policies & Quality Rater Guidelines (QRG) updates

> **Evidence Gate**: Only accept changes backed by primary vendor documentation, official changelogs, or confirmed status dashboard announcements. Never rewrite rules from speculative third-party SEO commentary, social posts, or unconfirmed ranking-volatility chatter.

---

## Stage 2: Ecosystem Drift Diff

Compare every verified primary-source change since the last `Last verified` date against three layers:

1. **Reference Docs (`skills/seo/references/*.md`)**:
   - `google-search-changelog.md` — AI Overviews / AI Mode behavior, snippet/inclusion controls, CWV thresholds, major rich result removals.
   - `schema-status.md` — Newly supported types, changed required properties, retired or hard-deprecated Google Rich Result types.
   - `crawlers-and-bots.md` — New or renamed user-agent tokens across `search`, `ai_search`, `ai_training`, and `ai_user_fetcher` categories.
   - `qrg-and-spam-policies.md` — New or clarified spam policies (Scaled Content Abuse, Site Reputation Abuse, Expired Domain Abuse) and QRG / E-E-A-T updates.
2. **Affected Specialist Skills**:
   - Check `seo-schema`, `seo-geo`, `seo-technical`, `seo-content`, `seo-deslop`, `seo-ecommerce`, `seo-programmatic`, and `seo-gsc-ops` for stale thresholds, outdated bot names, or deprecated rich-result promises.
3. **Engine Rule Catalog (`internal/rules/catalog.json`)**:
   - Compare `seo-engine rules --json` against verified schema deprecations, required properties, crawler tokens, and CWV thresholds to identify any Go engine rule drift.

Produce a concise **Drift Diff Table** listing: `Area | Previous Rule | Verified Change | Effective Date | Primary Source URL | Files Affected`.

---

## Stage 3: Propagate & Verify

1. **Update reference docs first**:
   - Record each verified change with its **effective date** and **primary source URL** in the corresponding `skills/seo/references/*.md` file.
   - Bump `- **Last verified**: \`YYYY-MM-DD\`` in every reviewed reference file (even if no changes occurred, confirming the review date).
2. **Propagate to affected skills**:
   - Update only the `skills/*/SKILL.md` files impacted by the diff so skills stay concise and link back to `skills/seo/references/` as the single source of truth.
3. **Sync Go engine rules (when catalog drifted)**:
   - Update `internal/rules/catalog.json` (and any affected validators/hooks if behavior changed).
   - Run the full Go test suite with race detection before finishing:
     ```bash
     go test -race ./...
     ```
4. **Review summary**:
   - Summarize the `git diff` grouped by References, Skills, and Engine Rules, including every primary source URL cited and test status.

---

## Monthly Automation Template (`/schedule`)

To check for official ecosystem changes automatically on the 1st of each month, set up a recurring job via `/schedule` (or Antigravity's `schedule` tool):

```json
{
  "CronExpression": "0 9 1 * *",
  "Prompt": "Run the seo-ecosystem-sync skill: check Last verified dates in skills/seo/references/*.md and seo-engine rules --json, research official Google Search Central, Schema.org, web.dev CWV, and AI crawler docs for changes since the last verification date, and report a cited Ecosystem Drift Diff (plus proposed edits if any rule drifted)."
}
```
