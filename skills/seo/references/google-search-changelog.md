# Google Search Ecosystem Changelog & AI Search Guidance

- **Last verified**: `2026-12-01`
- **Maintained by**: `seo-ecosystem-sync` skill
- **Primary sources**:
  - Google Search Central Documentation & Changelog: https://developers.google.com/search/docs
  - AI Features and Your Website: https://developers.google.com/search/docs/appearance/ai-features
  - Google Search Status Dashboard: https://status.search.google.com/
  - Core Web Vitals (web.dev): https://web.dev/articles/vitals

---

## 1. AI Overviews & AI Mode

- **Crawling & Indexing**: Both AI Overviews and AI Mode draw directly from Google's core Search index crawled by standard `Googlebot`. There is **no separate AI search crawler** required to appear in AI Overviews or AI Mode.
- **Retrieval Architecture**: Google combines core ranking systems with **retrieval-augmented generation (RAG / grounding)** and **query fan-out** (issuing multiple related subtopic queries to synthesize answers and cite diverse supporting pages).
- **Optimization Implications**:
  - Standard technical SEO (crawlability, indexability, canonical hygiene, clean HTML text) is a hard prerequisite.
  - Because query fan-out retrieves passages across subtopics, clear heading hierarchies, self-contained direct-answer paragraphs (40–80 words), comparison tables, and unambiguous entity naming directly improve passage-level citability.
  - Google's spam policies—including **Scaled Content Abuse**—explicitly apply to AI Overviews and AI Mode.

## 2. AI Inclusion & Snippet Controls

Site owners have two distinct control layers in Google Search:

1. **Search Console Generative AI Control** (`Search Console > Settings > Search generative AI`):
   - **Included (default)**: Indexed, snippet-eligible pages can appear in and ground AI Overviews, AI Mode, and generative AI features in Discover.
   - **Excluded**: Opts the property out of generative AI search features within 1–2 days without affecting standard organic Search rankings or foundation model training (governed separately by `Google-Extended`).
2. **Page & Element Snippet Directives** (HTML meta / HTTP `X-Robots-Tag` / attributes):
   - `nosnippet`: Prevents text snippets in standard Search *and* blocks page text from being used as direct input/preview for AI Overviews and AI Mode.
   - `max-snippet:[number]`: Caps maximum character length of snippets used in previews and generative summaries.
   - `data-nosnippet` (HTML attribute on `span`, `div`, `section`): Excludes specific inline regions from snippets and AI summaries while keeping the rest of the page eligible.

## 3. Core Web Vitals Baseline

| Metric | Good | Needs Improvement | Poor | Notes |
|---|---|---|---|---|
| **LCP** (Largest Contentful Paint) | `<= 2.5s` | `2.5s – 4.0s` | `> 4.0s` | Loading performance (75th percentile field data) |
| **INP** (Interaction to Next Paint) | `<= 200ms` | `200ms – 500ms` | `> 500ms` | Responsiveness; replaced FID in March 2024 |
| **CLS** (Cumulative Layout Shift) | `<= 0.1` | `0.1 – 0.25` | `> 0.25` | Visual stability |

- **FID (First Input Delay)** was deprecated and removed across Google tooling in September 2024. Never report or recommend FID.

## 4. Major Rich Results Removals (2025–2026)

See [schema-status.md](./schema-status.md) for the full table. High-impact removals:
- **Sep 2025**: `Course` (Course Info), `Occupation` (Estimated Salary), `LearningVideo`, `SpecialAnnouncement`, `VehicleListing` (`Car`), `ClaimReview`, and `BookActions` phased out / removed from Search Console reporting and rich results.
- **Jan 6, 2026**: `PracticeProblem` (`Quiz`) documentation and rich result support completely removed.
- **May 7, 2026**: `FAQPage` rich results retired for **all remaining sites** (previously restricted to government/health sites since 2023); Search Console FAQ reporting sunsetted mid-2026.

> **Important**: Retaining deprecated markup does **not** cause a ranking penalty, but it will no longer generate rich results or Search Console appearance metrics (and BigQuery appearance columns return `NULL`).
