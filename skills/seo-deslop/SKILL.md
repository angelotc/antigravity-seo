---
name: seo-deslop
description: Content authenticity, anti-slop, and Scaled Content Abuse audit — combines seo-engine deslop deterministic heuristics with Information Gain and E-E-A-T evaluation to remediate generic or mass-produced AI copy.
---

# Content Authenticity, Anti-Slop & Scaled Content Abuse Audit

Detects generic, templated, or low-value copy — whether written by LLMs, scripts, or humans — and turns it into high-information-gain content aligned with Google's spam policies and Quality Rater Guidelines.

- **Policy reference**: `skills/seo/references/qrg-and-spam-policies.md`
- **Complementary skill**: `seo-content` (full E-E-A-T and hub-and-spoke architecture)

---

## Phase 1: Quantitative Slop Scan

Run the deterministic Go engine heuristics alongside the content analyzer:

```bash
seo-engine deslop <url> --json
seo-engine content <url> --json
```

### Interpreting `seo-engine deslop` Metrics

| Field | What It Measures | Action Threshold |
|---|---|---|
| `authenticity_score` | Composite 0–100 score combining cliché rate, burstiness, repetition, and concrete evidence | `< 70` needs editorial rewrite; `< 50` high spam/slop risk |
| `slop_risk` | Overall risk tier (`low`, `moderate`, `high`, `critical`) | Remediate any `high` or `critical` page before publishing or scaling |
| `cliche_density_per_1k` | AI/corporate filler phrases per 1,000 words ("delve into", "fast-paced digital landscape", "game-changer", "tapestry", "unlock the power") | Flag elevated density and strip all empty transitions |
| `sentence_burstiness` | Sentence-length variance (human prose mixes short punchy sentences with longer explanations; robotic copy clusters tightly) | Low variance signals unedited machine cadence |
| `repetition_ratio` | Repeated n-grams, recycled paragraph structures, and boilerplate phrasing across sections | High ratio indicates padding or template interpolation |
| `evidence_signals` | Presence of concrete specifics: dates, quantitative metrics, citations/outbound primary links, tables, author/update attribution | Missing or zero evidence signals = zero verifiable utility |

### CI / Pre-Publish Quality Gate

Block low-authenticity drafts or templates in CI or pre-deploy checks (exits with code `3` when threshold is met):

```bash
seo-engine deslop <url> --fail-on warning --json   # strict gate for editorial pages
seo-engine deslop <url> --fail-on critical --json  # baseline gate for bulk/template checks
```

---

## Phase 2: Scaled Content Abuse & Information Gain Rubric

Read `skills/seo/references/qrg-and-spam-policies.md` and evaluate qualitative originality:

1. **Method-Agnostic Policy Rule**:
   - Using AI is **not** banned by Google. The policy violation (**Scaled Content Abuse**) is producing pages at scale with little or no distinct user value — across both standard Search and AI Overviews / AI Mode.
2. **Top-3 SERP Information Gain Benchmark**:
   - Run `search_web` for the page's primary target query and inspect the top 3 ranking pages.
   - Apply the **Information Gain Test**:
     > *"If a reader already read the top 3 ranking pages, what specific fact, proprietary dataset, real constraint, screenshot, calculation, or first-hand lesson does this page add?"*
   - If the answer is "nothing beyond rephrasing the same consensus outline," mark the page as **Zero-Gain** regardless of word count.
3. **Cross-Template Duplication Check** (for programmatic or multi-location pages):
   - Sample 3–5 sibling URLs with `seo-engine deslop` and `seo-engine crawl <section-url> --json`. If siblings differ only by swapped city/keyword tokens, halt rollout and enforce the quality gates in `seo-programmatic`.

---

## Phase 3: Concrete Remediation Checklist

Apply targeted editorial fixes rather than superficial paraphrasing:

- [ ] **Cut filler & clichés**: Delete throat-clearing intros ("In today's ever-evolving...") and start with a direct, verifiable answer or thesis in paragraph 1.
- [ ] **Inject concrete numbers & constraints**: Replace vague adjectives ("fast", "affordable", "seamless") with exact measurements, prices, limits, timeframes, and failure conditions.
- [ ] **Add first-hand proof**: Include original screenshots, benchmarks, worked examples, real trade-offs observed in practice, or step-by-step edge cases.
- [ ] **Cite primary sources**: Link out to official documentation, regulations, research studies, or primary datasets instead of asserting uncited claims.
- [ ] **Establish verifiable authorship**: Add a real author byline, relevant credentials, accurate `datePublished` / `dateModified` (only updated on real revisions), and linked `Person` schema (`sameAs`).
- [ ] **Build unique decision artifacts**: Add at least one original comparison table, checklist, calculator, or decision tree that no sibling page shares.
- [ ] **Prune or consolidate zero-gain URLs**: For thin programmatic or redundant blog posts that cannot earn distinct information gain, merge them into stronger hub pages (`301` redirect) or `noindex`/remove them.

Re-run `seo-engine deslop <url> --json` after editing to verify `authenticity_score` improved and `slop_risk` dropped to `low`.
