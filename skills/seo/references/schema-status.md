# Google Rich Results & Schema.org Status Reference

- **Last verified**: `2026-12-01`
- **Engine sync target**: `seo-engine rules --section schema --json` (`internal/rules/catalog.json`)
- **Primary sources**:
  - Google Search Gallery (Structured Data): https://developers.google.com/search/docs/appearance/structured-data/search-gallery
  - Schema.org Releases: https://schema.org/docs/releases.html

---

## 1. Active Priority Schema Types (Validated by `seo-engine`)

| Type | Required / Key Properties Validated | Primary Use Case |
|---|---|---|
| `Organization` | `name`, `url` (recommend `logo`, `sameAs`) | Brand entity identity & Knowledge Graph grounding |
| `WebSite` | `name`, `url` | Site-level identity |
| `LocalBusiness` | `name`, `address`, `telephone` | Physical storefronts, offices, service locations |
| `Article` / `NewsArticle` / `BlogPosting` | `headline`, `datePublished`, `author`, `image` | Editorial, blog, news content |
| `Product` | `name`, `image`, `offers` (`price`/`lowPrice`, `priceCurrency`) | E-commerce PDPs (recommend `MerchantReturnPolicy`, `shippingDetails`, `ProductGroup` for variants) |
| `BreadcrumbList` | `itemListElement` | URL hierarchy breadcrumbs in SERP |
| `Event` | `name`, `startDate`, `location` | Live/online events |
| `VideoObject` | `name`, `thumbnailUrl`, `uploadDate` | Video pages & clips |
| `Recipe` | `name`, `image`, `recipeIngredient` | Culinary content |
| `JobPosting` | `title`, `datePosted`, `hiringOrganization`, `jobLocation` | Careers / job boards |
| `Person` | `name` (recommend `url`, `sameAs`, `jobTitle`) | Author E-E-A-T entity linking |
| `RealEstateListing` | `name`, `url`, `datePosted` | Property & real estate portals |

## 2. Retired & Deprecated Google Rich Result Types

| Type | Status | Effective Date | Engine Behavior | Guidance |
|---|---|---|---|---|
| `HowTo` | Deprecated | Sep 2023 | Lint **block** / Audit warning | Do not add new markup; no rich results rendered. |
| `SpecialAnnouncement` | Deprecated | Sep 2025 | Lint **block** / Audit warning | Documentation and rich result support removed. |
| `ClaimReview` | Deprecated | Late 2025 | Lint **block** / Audit warning | Fact-check Search Console reporting removed. |
| `VehicleListing` | Deprecated | Sep 2025 | Lint **block** / Audit warning | Phased out of rich results and docs. |
| `EstimatedSalary` | Deprecated | Sep 2025 | Lint **block** / Audit warning | Removed from Search Console and Rich Results Test. |
| `LearningVideo` | Deprecated | Sep 2025 | Lint **block** / Audit warning | Phased out alongside 2025 cleanup. |
| `CourseInfo` | Deprecated | Sep 2025 | Lint **block** / Audit warning | Course Info rich results & GSC reporting dropped. |
| `BookActions` | Deprecated | Late 2025 | Lint **block** / Audit warning | Phased out from search visual enhancements. |
| `PracticeProblem` | Deprecated | Jan 6, 2026 | Lint **block** / Audit warning | Deprecated Nov 2025; docs & support removed Jan 2026. |
| `Quiz` | Deprecated | Jan 6, 2026 | Lint **block** / Audit warning | Underlying type for Practice Problems; removed Jan 2026. |
| `FAQPage` | Retired (Rich Results) | May 7, 2026 | Audit **warning** (no lint block) | Google stopped generating FAQ rich results for **all** sites on May 7, 2026 (including gov/health) and sunsetted GSC FAQ reporting. Keeping it causes no penalty and can remain purely as semantic Q&A markup, but never promise FAQ rich snippets. |
| `Course` | Retired (Rich Results) | Sep 2025 | Audit **warning** | Google dropped Course Info rich result reporting; keep only if needed for general schema.org semantics. |

## 3. Quality Gate Rules (Enforced by `hooks/schema_linter.sh`)

- **Block (exit 2)**:
  - Any hard-deprecated type listed above (`HowTo`, `SpecialAnnouncement`, `ClaimReview`, `VehicleListing`, `EstimatedSalary`, `LearningVideo`, `CourseInfo`, `BookActions`, `PracticeProblem`, `Quiz`).
  - Unreplaced template placeholders (`[Business Name]`, `[Your ...]`, `REPLACE_*`, `TODO`, `FIXME`).
- **Warn (exit 0 + stderr)**:
  - Invalid JSON syntax in `<script type="application/ld+json">`.
  - Missing `@context` or `@type`.
- **Policy note**: Never fabricate `AggregateRating`, `Review`, prices, or availability that do not visibly appear on the page.
