---
name: seo-local
description: Local SEO and Google Maps / Map Pack audit — Google Business Profile optimization, NAP consistency, LocalBusiness schema validation, local citations, geo-grid rank tracking methodology, and review intelligence. Use for local business, "near me", "map pack", "local pack", or Google Maps visibility questions.
---

# Local SEO & Map Pack Visibility Audit

Combines entity verification (`LocalBusiness` schema + NAP citations), Google Business Profile (GBP) optimization, geo-grid rank analysis, and review intelligence to win both Local Pack / Google Maps and localized organic rankings.

- **Schema reference**: `skills/seo/references/schema-status.md`
- **Multi-location quality gates**: `seo-programmatic` (doorway-page & Scaled Content Abuse gates)

---

## 1. `LocalBusiness` Schema (Engine-Verified)

```bash
seo-engine schema <location-url> --json
```

The engine validates `LocalBusiness` for `name`, `address`, and `telephone`. Also verify:
- `address` matches GBP verbatim (street-level formatting, suite numbers, postal code).
- `geo` (`latitude` / `longitude`), `openingHoursSpecification`, and `sameAs` (GBP/social/directory profiles).
- `aggregateRating` is included **only** when backed by genuine, visible first-party reviews.
- `url` points to the dedicated location landing page (not the root homepage for multi-location businesses).

---

## 2. NAP Consistency & Local Citations

Use `search_web` for `"<business name>" "<phone>"` and `"<business name>" "<address>"` to surface active citations.
- Compare Name, Address, and Phone formatting across the top 15 results (GBP, Apple Business Connect, Bing Places, core aggregators, vertical directories, social profiles).
- Flag every variation (old phone numbers, inconsistent abbreviations, duplicate listings) — inconsistent NAP splits entity signals and depresses Map Pack trust.

---

## 3. Google Business Profile (GBP) Audit Checklist

- **Categories**: Primary category matches the highest-intent core service; add relevant secondary categories without keyword stuffing.
- **Landing URL**: Website link points to the matching city/service location page (tagged cleanly with UTM parameters where analytics tracking is needed).
- **Services & Attributes**: Complete services list with concise descriptions, accurate hours (including holiday hours), and verified booking/appointment links.
- **Media & Activity**: Fresh, authentic photos (`< 90 days` old: storefront, team, real completed work), weekly GBP posts/offers, and owner-answered Q&A seeded with real customer questions.
- **Retired Surfaces**: Confirm no references remain to retired GBP chat or `.business.site` URLs.

---

## 4. Map Pack & Geo-Grid Rank Tracking Methodology

Map Pack rankings vary sharply by searcher coordinates due to proximity weighting. Sample a coordinate grid around the service area:
- **Grid layout**: Business pin (center) + 8 compass points (`N, NE, E, SE, S, SW, W, NW`) at `~1–2 km` and `~5 km` radii for metro areas (wider radii for rural service-area businesses).
- **Queries**: Track primary `"<service> near me"` and `"<service> <city>"` terms at each coordinate, recording rank `1–20+` or `not listed`.
- **Diagnosis**:
  - Weak near the pin → fix primary category, NAP conflicts, GBP completeness, or suspension/filter issues.
  - Strong at center but red clusters farther out → proximity gap; strengthen local prominence (reviews, local backlinks, local proof on landing pages) rather than spinning up thin doorway pages.

---

## 5. Review Intelligence & Policy Hygiene

- **Benchmark**: Compare review volume, average rating, recency velocity, and owner response rate against the top-3 Map Pack competitors.
- **Voice-of-Customer Mining**: Extract recurring service phrases, objections, and neighborhood mentions from your reviews and competitors' reviews → feed directly into location landing-page copy and Q&A.
- **Response Discipline**: Respond to every review (especially negatives) promptly and naturally reference the service performed.
- **Policy Red Flags**: Never gate reviews, pay for/incentivize reviews, or fabricate testimonials — flag any such practice for immediate removal.

---

## 6. Local Landing Pages (Anti-Doorway Guard)

Build one landing page per profitable `city × service` combination, each featuring genuine local proof (completed local projects, team photos, localized reviews, neighborhood landmarks, service-specific pricing/constraints). Guard against thin city-swap doorway pages using `seo-programmatic` and `seo-deslop` (`seo-engine deslop <url> --json`).
