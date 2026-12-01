# Benchmarks & Cost Comparison

> [!NOTE]
> **Point-in-time snapshot (`September 2026 rates`)**: Model pricing, token rates, and upstream tooling evolve rapidly. This document preserves the historical September 2026 comparison that previously lived in the root [README.md](../README.md).

## claude-seo + Claude Opus 5 vs. antigravity-seo + Gemini 3.8 Flash

| Dimension | claude-seo + Claude Opus 5 | antigravity-seo + Gemini 3.8 Flash | Advantage |
|---|---|---|---|
| **Input / Output Token Cost** | $5.00 / $25.00 per 1M | **$0.75 / $3.75 per 1M** | **6.7x cheaper** |
| **Single Page Audit** (~50k in / 10k out) | ~$0.50 | **~$0.075** | **~85% savings** |
| **Full Site Audit** (20 pages, ~400k in / 80k out) | **~$4.00 – $8.00+** | **~$0.60** | **~85% – 90% savings** |
| **Multi-Agent Swarm Crawls** | Not supported (single model tier) | **~$0.12 – $0.20** (via `flash_lite`) | **~25x – 40x cheaper** |
| **Live SERP & Crawl Data** | Optional paid SaaS MCPs (DataForSEO, Firecrawl, Ahrefs) | ✅ **Native `search_web` & Common Crawl** | **Zero paid subscriptions** |
| **Engine Runtime** | Python venv, pip dependencies, Playwright | ✅ **Single Go binary (`seo-engine`)** | **No Python venv or browser daemon; small pure-Go dependency footprint** |
| **Google Search Console** | External Node/Python scripts | ✅ **Native RSA JWT exchange** | **Built-in auth & queries** |

*Pricing based on September 2026 rates. Multi-agent crawls fan out to `flash_lite` subagents for penny-scale execution.*

## Key Architectural Differences

1. **Token Economics**: Claude Opus 5 thinking traces bill at $25/1M, making multi-page audits costly ($4–$8+). Gemini 3.8 Flash ($0.75 / $3.75) cuts costs by 85–90% (~$0.60), while `flash_lite` subagent swarms handle raw crawling for <$0.15.
2. **Small Pure-Go Engine**: `seo-engine` is a standalone binary (deps: `golang.org/x/net`, `golang.org/x/text`, `github.com/go-pdf/fpdf`) that eliminates Python venvs, pip modules, and headless browser daemons.
3. **Native Grounding**: Live Google SERP analysis and markdown extraction use Antigravity's built-in `search_web` and `read_url_content` without paid third-party MCPs.
4. **Built-in GSC & Backlinks**: Direct RSA/PKCS8 JWT authentication for Google Search Console and keyless Common Crawl CDX index lookups.
5. **Native A4 PDF Reports**: Built-in PDF report generation (`--pdf`) via `fpdf` with an embedded font covering Latin + Japanese — no external renderer (no WeasyPrint, no headless Chromium) needed.
