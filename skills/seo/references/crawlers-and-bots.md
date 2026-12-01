# Search & AI Crawlers Reference (`robots.txt` Policy)

- **Last verified**: `2026-12-01`
- **Engine sync target**: `seo-engine rules --section crawlers --json` (`internal/rules/catalog.json`)
- **Primary sources**:
  - Google Crawlers Overview: https://developers.google.com/search/docs/crawling-indexing/overview-google-crawlers
  - OpenAI Bots: https://platform.openai.com/docs/bots
  - Anthropic Bots: https://support.anthropic.com/en/articles/8896518-does-anthropic-crawl-data-from-the-web-and-how-can-site-owners-block-the-crawler
  - Perplexity Crawlers: https://docs.perplexity.ai/guides/bots

---

## 1. Crawler Taxonomy

Modern AI platforms separate web bots into **three distinct operational roles**. Conflating them causes site owners to accidentally kill AI search referral traffic when they only meant to opt out of model training:

1. **Search / AI Search Indexers**: Crawl to index pages for organic search rankings, AI Overviews/AI Mode, and live cited answers.
2. **AI Training Crawlers**: Crawl to collect datasets for training foundation models. Blocking these does **not** impact search indexing or citations.
3. **User-Triggered Fetchers**: Fetch a single URL live on demand because a human user pasted a link or asked an assistant to inspect that page.

---

## 2. Canonical Bot Catalog (Tracked by `seo-engine robots`)

| User-Agent Token | Vendor | Category | Purpose & Impact of Blocking |
|---|---|---|---|
| `Googlebot` | Google | `search` | Core Google Search, AI Overviews, and AI Mode. **Blocking removes the site from Google Search and AI Overviews.** |
| `Google-Extended` | Google | `ai_training` | Controls Gemini / Vertex AI foundation model training & select grounding products. **Blocking has zero effect on Google Search, AI Overviews, or AI Mode.** |
| `Google-CloudVertexBot` | Google | `ai_user_fetcher` | Crawls explicitly requested by site owners for custom Vertex AI Agents. Zero impact on Search or public AI Overviews. |
| `OAI-SearchBot` | OpenAI | `ai_search` | Indexes pages for ChatGPT Search citations and summaries. **Allow** to stay visible in ChatGPT Search. |
| `GPTBot` | OpenAI | `ai_training` | Collects web content for OpenAI model training. Safe to block without losing ChatGPT Search citations. |
| `ChatGPT-User` | OpenAI | `ai_user_fetcher` | On-demand live fetch triggered when a user asks ChatGPT to read a URL. |
| `Claude-SearchBot` | Anthropic | `ai_search` | Builds the web search index powering Claude citations and web retrieval. **Allow** for Claude search discovery. |
| `ClaudeBot` | Anthropic | `ai_training` | Collects web text for Claude model training. Safe to block without harming `Claude-SearchBot` search indexing. |
| `Claude-User` | Anthropic | `ai_user_fetcher` | On-demand live fetch when a user directs Claude to read a specific URL. |
| `PerplexityBot` | Perplexity | `ai_search` | Crawls and indexes sites for Perplexity answers and citations (search grounding, not core model training). |
| `Perplexity-User` | Perplexity | `ai_user_fetcher` | On-demand live page retrieval triggered by an individual Perplexity user query. |
| `Applebot-Extended` | Apple | `ai_training` | Controls Apple Intelligence model training without affecting Spotlight/Siri Search (`Applebot`). |
| `CCBot` | Common Crawl | `crawler` | Public Common Crawl web archive (widely used in open training corpora and research). |
| `Bytespider` | ByteDance | `ai_training` | ByteDance search/AI data collection crawler. |

---

## 3. Recommended `robots.txt` Policy Patterns

### Pattern A: Maximize Search & AI Citations, Opt Out of Model Training
```text
# Allow Search & AI Citation Indexers
User-agent: Googlebot
Allow: /

User-agent: OAI-SearchBot
Allow: /

User-agent: Claude-SearchBot
Allow: /

User-agent: PerplexityBot
Allow: /

# Allow On-Demand User Fetchers
User-agent: ChatGPT-User
Allow: /

User-agent: Claude-User
Allow: /

User-agent: Perplexity-User
Allow: /

# Opt Out of Foundation Model Training
User-agent: Google-Extended
Disallow: /

User-agent: GPTBot
Disallow: /

User-agent: ClaudeBot
Disallow: /

User-agent: Applebot-Extended
Disallow: /

User-agent: CCBot
Disallow: /

User-agent: Bytespider
Disallow: /
```

### Audit Checklist
- Run `seo-engine robots <url> --json` and inspect `ai_crawlers` grouped by category (`search`, `ai_search`, `ai_training`, `ai_user_fetcher`).
- Flag **CRITICAL** if `Googlebot` is blocked or `has_global_block` is true on a production site.
- Flag **WARNING** if `OAI-SearchBot`, `Claude-SearchBot`, or `PerplexityBot` are accidentally caught by a wildcard or overly broad block when the site wants AI discovery.
- Note that `robots.txt` updates generally propagate to search crawlers within ~24 hours; user-triggered fetchers may behave differently depending on user initiation.
