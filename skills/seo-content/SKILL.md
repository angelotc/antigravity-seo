---
name: seo-content
description: Specialist skill for content quality, E-E-A-T evaluation, search intent matching, and topical cluster architecture.
---

# Content Quality & E-E-A-T Specialist Skill

Audits content against Google's Quality Rater Guidelines (QRG), Helpful Content signals, and spam policies focusing on Experience, Expertise, Authoritativeness, Trustworthiness (E-E-A-T), and Information Gain.

- **Policy & QRG reference**: `skills/seo/references/qrg-and-spam-policies.md`
- **Anti-slop & Scaled Content Abuse specialist**: `seo-deslop`

---

## Engine-Assisted Content & Authenticity Audit

Run both quantitative analyzers first, then apply the qualitative rubric below:

```bash
seo-engine content <url> --keyword "<target phrase>" --json
seo-engine deslop <url> --json
```

- `content` measures word count, heading hierarchy (skipped levels), author byline and date signals, answer blocks (40–80 words), AI-citation passages (130–180 words), and keyword placement.
- `deslop` measures `authenticity_score`, `slop_risk`, AI cliché density, sentence burstiness, boilerplate repetition, and concrete evidence signals. If `authenticity_score < 70` or `slop_risk` is `high`/`critical`, run the full remediation workflow in **`seo-deslop`**.

---

## E-E-A-T & Information Gain Assessment Checklist

1. **Experience (First-Hand Knowledge)**:
   - Does the page include real usage observations, original photos/screenshots, concrete measurements, or worked case outcomes?
   - Flag generic summaries that merely paraphrase the top 3 SERP competitors without adding new value (**Information Gain Test** — see `skills/seo/references/qrg-and-spam-policies.md`).

2. **Expertise (Credential Proof)**:
   - Are author bylines present with verifiable biographical details, relevant credentials, and linked `Person` schema (`sameAs`)?
   - Does the copy handle real domain constraints, trade-offs, and edge cases accurately?

3. **Authoritativeness (Topical Depth)**:
   - Does the site build cohesive **Hub-and-Spoke** clusters (a pillar Hub supported by tightly scoped Spokes interconnected via contextual internal links) rather than scattered trend-chasing posts?
   - Check for **Site Reputation Abuse** risk: flag directories or affiliate hubs published outside the domain's core expertise without close first-party editorial oversight.

4. **Trustworthiness (Foundational Safety — Most Critical Pillar)**:
   - Clear business identity (About, Contact, legal entity, Privacy Policy, Terms of Service), primary-source citations, and honest `datePublished` / `dateModified` timestamps (never fake "updated" dates without substantive revisions).
   - For YMYL topics (finance, health, legal, safety, property): transparent disclosures on fees, risks, qualifications, and jurisdiction-specific regulations.

5. **Scaled Content Abuse Guard**:
   - AI assistance is permitted when backed by real editorial oversight and distinct value; mass-produced thin pages or templated "answer-block" farms violate spam policy in both organic Search and AI Overviews / AI Mode. Gate drafts in CI with `seo-engine deslop <url> --fail-on warning --json`.
