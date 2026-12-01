# Google Quality Rater Guidelines (QRG) & Search Spam Policies Reference

- **Last verified**: `2026-12-01`
- **Maintained by**: `seo-ecosystem-sync` skill
- **Primary sources**:
  - Google Search Spam Policies: https://developers.google.com/search/docs/essentials/spam-policies
  - Creating Helpful, Reliable, People-First Content: https://developers.google.com/search/docs/fundamentals/creating-helpful-content
  - Search Quality Rater Guidelines (PDF): https://guidelines.raterhub.com/searchqualityevaluatorguidelines.pdf

---

## 1. Core Spam Policies Relevant to Modern Audits

### Scaled Content Abuse
- **Definition**: Generating many pages with the primary purpose of manipulating search rankings rather than helping users—regardless of whether produced by LLMs, automation, scraping, or humans.
- **Method-agnostic rule**: Using AI is **not** inherently a policy violation. The violation is **scale without distinct, original value**.
- **Applies to AI Features**: Google explicitly enforces scaled content abuse across both standard Search and generative experiences (AI Overviews / AI Mode). Mass-producing Q&A or "answer-block" pages purely to capture AI citations without editorial oversight violates policy.
- **Permitted vs. Prohibited Programmatic SEO**:
  - **Permitted**: Pages backed by proprietary/real-time structured data, genuine local inventory, original calculations, or distinct user utility per URL.
  - **Prohibited**: Thin city/keyword swaps (e.g., thousands of `"Best [Service] in [City]"` pages sharing boilerplate copy with only the city token replaced).

### Site Reputation Abuse ("Parasite SEO")
- **Definition**: Publishing third-party pages on a trusted host domain with little or no close first-party editorial oversight to exploit the host's ranking signals (e.g., white-label coupon hubs, outsourced affiliate reviews, unrelated sponsored directories).
- **Audit red flag**: Subdirectories or subdomains whose topic sharply diverges from the host site's core expertise and lacks first-party author accountability.

### Expired Domain Abuse
- **Definition**: Acquiring expired domains and repurposing them primarily to boost rankings of low-value or unoriginal content by riding residual authority.

---

## 2. E-E-A-T & Quality Rater Guidelines (QRG) Rubric

Human Quality Raters do not directly demote individual pages, but their ratings train and evaluate Google's ranking and spam systems (including SpamBrain).

| Pillar | What High-Quality Pages Demonstrate | Slop / Low-Quality Red Flags |
|---|---|---|
| **Experience** | First-hand usage, original photos/screenshots, real measurements, concrete case outcomes, specific trade-offs observed directly | Generic summaries paraphrasing top-3 SERP results; zero concrete examples or first-hand observations |
| **Expertise** | Verifiable author bio, credentials, linked `Person` schema (`sameAs`), domain-accurate terminology and edge cases | Anonymous or fabricated personas ("Editorial Team" on YMYL advice); shallow surface-level explanations |
| **Authoritativeness** | Cohesive topical coverage (hub-and-spoke clusters), original research/data cited externally, consistent entity presence | Disconnected trend-chasing posts across unrelated verticals |
| **Trustworthiness** | Most important E-E-A-T factor: transparent business identity, clear sourcing/citations, accurate dates, clear disclosures (especially YMYL: health, finance, legal, safety, property) | Uncited claims, stale "updated 2026" date-stamping without real revisions, hidden affiliations, hallucinated stats |

---

## 3. Information Gain & Anti-Slop Signals

When auditing with `seo-engine deslop <url> --json` and `seo-engine content <url> --json`, combine quantitative heuristics with qualitative **Information Gain** review:

- **Quantitative red flags (Go engine)**:
  - High AI cliché / filler phrase density ("delve into", "in today's fast-paced digital landscape", "game-changer", "tapestry", "unlock the power", "ever-evolving", "it's important to note").
  - Low sentence-length variance (robotic uniform rhythm) or high boilerplate/n-gram repetition.
  - Missing author attribution, missing publish/update dates, zero outbound citations to primary sources, zero concrete numbers/tables/data points.
- **Qualitative Information Gain test**:
  - Ask: *"If a reader already read the top 3 ranking pages, what specific fact, dataset, decision framework, screenshot, or first-hand lesson does this page add?"*
  - If the answer is "none", the page is at high risk under Helpful Content & Scaled Content Abuse systems—rewrite before publishing or consolidate/prune.
