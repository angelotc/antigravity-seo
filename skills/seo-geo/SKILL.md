---
name: seo-geo
description: Specialist skill for Generative Engine Optimization (GEO) and AI Search citability. Evaluates how well content is synthesized and cited by Google AI Overviews, AI Mode, ChatGPT Search, Claude, and Perplexity.
---

# Generative Engine Optimization (GEO) Specialist Skill

Optimizes content, passage structure, and crawler controls for generative search discovery, AI answer engines, and LLM-based retrieval.

- **Ecosystem references**:
  - `skills/seo/references/google-search-changelog.md` (AI Overviews, AI Mode, snippet controls)
  - `skills/seo/references/crawlers-and-bots.md` (canonical bot taxonomy & `robots.txt` patterns)
- **Engine catalog**: `seo-engine rules --section crawlers --json`

---

## 1. Google AI Overviews & AI Mode Architecture

- **Standard Crawl Pipeline**: AI Overviews and AI Mode draw directly from Google's core Search index crawled by `Googlebot`. There is no separate crawler required to appear in Google's AI search features.
- **RAG + Query Fan-Out**: Google combines core ranking with retrieval-augmented generation (RAG) and **query fan-out** — issuing multiple related subtopic queries to synthesize answers and cite supporting passages.
- **Spam Policy Parity**: Google's spam policies — including **Scaled Content Abuse** (`seo-deslop`) — apply directly to AI Overviews and AI Mode.
- **Inclusion & Snippet Controls**:
  - **Site-level toggle**: `Search Console > Settings > Search generative AI` (`Included` by default; `Excluded` opts out of AI Overviews / AI Mode / Discover AI features in 1–2 days without affecting organic rankings or `Google-Extended` training controls).
  - **Page/element directives**: `nosnippet` (blocks text snippets and AI Overview grounding), `max-snippet:[n]` (caps snippet length), and inline `data-nosnippet` attributes (excludes specific DOM blocks while keeping the rest of the page eligible).

---

## 2. Passage-Level Citability Principles

1. **Answer-First Structure (Inverted Pyramid)**:
   - Open every key section with a direct, self-contained factual answer (40–80 words) before expanding into nuance or edge cases so RAG chunkers can extract the claim cleanly.
2. **Query Fan-Out Coverage**:
   - Anticipate the subtopic questions a synthesizer fans out into (definitions, thresholds, costs, eligibility, trade-offs, comparison tables) and give each its own descriptive `<h2>`/`<h3>` heading.
3. **Entity Salience & Unambiguous Naming**:
   - Use canonical full entity names (products, jurisdictions, standards, versions) instead of ambiguous pronouns ("it", "they"), and ground entities via JSON-LD `sameAs` (`seo-schema`).
4. **Information Density & Verifiable Proof**:
   - Prefer structured tables, concrete numbers, dated specifications, and primary-source citations over vague prose. Run `seo-engine content <url> --json` and `seo-engine deslop <url> --json` to verify answer blocks and evidence signals.
5. **`/llms.txt` & `/llms-full.txt` Discovery**:
   - Audit with `seo-engine llms <url> --json` (checks existence, H1 title, sections, and markdown link coverage).
   - Treat `/llms.txt` as a clean documentation map for AI agents and fetchers, not a guaranteed ranking or citation lever.

---

## 3. AI Crawler Governance (`robots.txt`)

Run `seo-engine robots <url> --json` and evaluate bots strictly by their **three operational categories** (see `skills/seo/references/crawlers-and-bots.md`):

| Category | User-Agent Tokens | Impact of Blocking |
|---|---|---|
| **Search & AI Search Indexers** | `Googlebot`, `OAI-SearchBot`, `Claude-SearchBot`, `PerplexityBot` | **Blocks search visibility and live AI search citations.** Keep allowed unless intentionally de-indexing. |
| **AI Training Crawlers** | `Google-Extended`, `GPTBot`, `ClaudeBot`, `Applebot-Extended`, `CCBot`, `Bytespider` | **Opts out of model training datasets only.** Blocking has zero impact on Google Search, AI Overviews/AI Mode, ChatGPT Search, or Claude search citations. |
| **User-Triggered Fetchers** | `ChatGPT-User`, `Claude-User`, `Perplexity-User`, `Google-CloudVertexBot` | **Blocks live on-demand fetches** when a user explicitly asks an assistant (or site-owned Vertex agent) to read a URL. |

### Audit Red Flags
- **CRITICAL**: `Googlebot` blocked or wildcard `Disallow: /` on production.
- **WARNING**: Blocking `OAI-SearchBot`, `Claude-SearchBot`, or `PerplexityBot` accidentally when the site owner only intended to block training crawlers (`GPTBot`, `ClaudeBot`, `Google-Extended`).
