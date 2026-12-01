---
name: seo
description: Universal SEO, GEO (Generative Engine Optimization), and technical site auditing router and quick triage orchestrator. Use whenever the user asks for an SEO audit, site health check, schema validation, sitemap inspection, or AI search citability review.
---

# Antigravity SEO & GEO Orchestrator

Universal router and quick-triage workflow combining the Go `seo-engine` with Antigravity native tools (`read_url_content`, `search_web`, `invoke_subagent`) and canonical ecosystem references.

## Ground Truth & Rule Sync
Before citing rich-result eligibility, crawler behavior, CWV thresholds, or spam policies, check:
- Reference docs: `skills/seo/references/` (`google-search-changelog.md`, `schema-status.md`, `crawlers-and-bots.md`, `qrg-and-spam-policies.md`)
- Live engine catalog: `seo-engine rules --json`

---

## Specialist Routing Table

Delegate immediately when the user's request maps to a focused workflow:

| User Goal | Route To | Primary Engine Command(s) |
|---|---|---|
| Full-domain / multi-page site audit | `seo-audit` | `crawl`, `sitemap`, parallel `page` |
| Deep audit of one specific URL | `seo-page` | `page`, `deslop`, `gsc inspect` |
| Technical SEO, CWV, canonicals, SPA/JS DOM | `seo-technical` | `headers`, `audit`, `crawl`, `psi`, `crux` |
| Structured data / JSON-LD / Rich Results | `seo-schema` | `schema`, `rules --section schema` |
| AI Overviews, AI Mode, ChatGPT/Perplexity GEO | `seo-geo` | `robots`, `llms`, `content` |
| Content quality, E-E-A-T, topical depth | `seo-content` | `content`, `deslop` |
| AI slop, authenticity, Scaled Content Abuse | `seo-deslop` | `deslop`, `content` |
| Search Console quick wins, CTR decay, indexation | `seo-gsc-ops` | `gsc query`, `gsc inspect` |
| Local SEO, GBP, NAP, Map Pack / Google Maps | `seo-local` | `schema` |
| E-commerce PDPs, variants, categories, feeds | `seo-ecommerce` | `schema`, `page`, `robots` |
| Programmatic SEO & doorway quality gates | `seo-programmatic` | `page`, `deslop`, `crawl`, `sitemap generate` |
| Images, alt text, CLS dimensions, formats | `seo-images` | `images` |
| International / multi-region `hreflang` | `seo-hreflang` | `hreflang`, `crawl` |
| Backlinks, Common Crawl, off-page authority | `seo-backlinks` | `backlinks` |
| Keyword clustering & hub-and-spoke mapping | `seo-cluster` | `search_web` |
| New article / landing-page content brief | `seo-content-brief` | `search_web`, `page` |
| Why a competitor outranks your page | `seo-competitor-pages` | `page`, `search_web` |
| Search experience & wireframe intent mapping | `seo-sxo` | `page`, `search_web` |
| Business-model 90-day SEO roadmap | `seo-plan` | `search_web` |
| Repeatable 5-stage growth loop | `seo-flow` | `page`, `gsc`, `drift` |
| Ongoing regression / baseline monitoring | `seo-drift` | `drift baseline`, `drift compare` |
| Refresh rules against official ecosystem changes | `seo-ecosystem-sync` | `rules`, `search_web` |

---

## Quick Triage Workflow (General / Unscoped Requests)

When a user asks for a fast health check on a URL or domain without specifying a narrow track:

1. **Transport & Crawler Pulse**:
   ```bash
   seo-engine headers <URL> --json
   seo-engine robots <URL> --json
   seo-engine llms <URL> --json
   ```
   Flag non-200 status codes, redirect chains, `X-Robots-Tag: noindex`, TTFB `> 800ms`, blocked `Googlebot`, or accidentally blocked AI search indexers (`OAI-SearchBot`, `Claude-SearchBot`, `PerplexityBot`).

2. **On-Page Snapshot & Authenticity**:
   ```bash
   seo-engine page <URL> --json
   seo-engine deslop <URL> --json
   ```
   Check `page_score`, schema errors/deprecations, canonical alignment, image CLS risks, and `authenticity_score` / `slop_risk`.

3. **Escalate by Scope**:
   - Need site-wide crawl, sitemap coverage, broken links, or multi-template sampling → hand off to **`seo-audit`**.
   - Need exhaustive single-URL breakdown with GSC inspection and competitor diff → hand off to **`seo-page`**.
   - Need live click/impression triage → hand off to **`seo-gsc-ops`**.

4. **Deliverable**:
   Present a concise Markdown scorecard (or Artifact for extensive reports) grouped into `> [!CRITICAL]`, `> [!WARNING]`, and `> [!TIP]` findings. For client-ready exports, run:
   ```bash
   seo-engine report <URL> --pdf --out seo-audit-report.pdf
   ```
