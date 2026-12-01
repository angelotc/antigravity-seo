---
name: seo-schema
description: Specialist skill for Schema.org structured data. Inspects, validates, and generates JSON-LD markup adhering to Google Rich Results requirements for any vertical.
---

# Schema.org Structured Data Specialist Skill

Enforces Google-compliant JSON-LD markup to unlock active rich results and ground brand/content entities. Templates below are vertical-neutral — pick the family matching the page type; the engine validates all of them.

- **Canonical status reference**: `skills/seo/references/schema-status.md`
- **Live engine catalog**: `seo-engine rules --section schema --json`

---

## Priority Schema Templates

1. **Organization (every site should ship one)**:
   ```json
   {
     "@context": "https://schema.org",
     "@type": "Organization",
     "name": "Example Co",
     "url": "https://example.com",
     "logo": "https://example.com/logo.png",
     "sameAs": [
       "https://x.com/exampleco",
       "https://www.linkedin.com/company/exampleco"
     ]
   }
   ```

2. **LocalBusiness (physical locations)** — engine requires `name`, `address`, `telephone`:
   ```json
   {
     "@context": "https://schema.org",
     "@type": "LocalBusiness",
     "name": "Example Bakery",
     "url": "https://examplebakery.com/springfield",
     "telephone": "+1-555-0100",
     "address": {
       "@type": "PostalAddress",
       "streetAddress": "12 Main Street",
       "addressLocality": "Springfield",
       "addressRegion": "IL",
       "postalCode": "62701",
       "addressCountry": "US"
     },
     "openingHoursSpecification": [{
       "@type": "OpeningHoursSpecification",
       "dayOfWeek": ["Monday", "Tuesday"],
       "opens": "08:00",
       "closes": "17:00"
     }]
   }
   ```

3. **Article / BlogPosting (content pages)** — engine requires `headline`, `datePublished`, `author`, `image`:
   ```json
   {
     "@context": "https://schema.org",
     "@type": "Article",
     "headline": "How to Choose the Right Running Shoe",
     "datePublished": "2026-09-01T09:00:00Z",
     "author": {"@type": "Person", "name": "Jane Doe", "url": "https://example.com/authors/jane"},
     "image": "https://example.com/images/running-shoes.jpg",
     "publisher": {"@type": "Organization", "name": "Example Co"}
   }
   ```

4. **Product & Variants (e-commerce)** — engine requires `name`, `image`, `offers` (with `price`/`lowPrice`, `priceCurrency`). Use `ProductGroup` (with `variesBy` and `hasVariant`) for multi-variant SKUs, and include `hasMerchantReturnPolicy` (`MerchantReturnPolicy`) + `shippingDetails` for Merchant Center / Shopping rich enhancements:
   ```json
   {
     "@context": "https://schema.org",
     "@type": "Product",
     "name": "Trail Runner X2",
     "image": "https://example.com/trail-runner-x2.jpg",
     "brand": {"@type": "Brand", "name": "ExampleGear"},
     "offers": {
       "@type": "Offer",
       "price": "129.99",
       "priceCurrency": "USD",
       "availability": "https://schema.org/InStock",
       "hasMerchantReturnPolicy": {
         "@type": "MerchantReturnPolicy",
         "applicableCountry": "US",
         "returnPolicyCategory": "https://schema.org/MerchantReturnFiniteReturnWindow",
         "merchantReturnDays": 30
       }
     }
   }
   ```

5. **Event** — engine requires `name`, `startDate`, `location`:
   ```json
   {
     "@context": "https://schema.org",
     "@type": "Event",
     "name": "City Marathon 2026",
     "startDate": "2026-11-08T07:30",
     "location": {"@type": "Place", "name": "Riverside Park", "address": "Springfield, IL"}
   }
   ```

6. **Other Active Vertical Types**: `BreadcrumbList`, `VideoObject`, `Recipe`, `JobPosting`, `Person`, `WebSite`, and `RealEstateListing` — each validated by `seo-engine schema`.

---

## Retired & Deprecated Types (2025–2026 Baseline)

Always consult `skills/seo/references/schema-status.md` before recommending rich-result types:

- **Hard-Deprecated (blocked by lint hook, flagged by engine)**:
  `HowTo`, `SpecialAnnouncement`, `ClaimReview`, `VehicleListing`, `EstimatedSalary`, `LearningVideo`, `CourseInfo`, `BookActions`, `PracticeProblem`, and `Quiz` (deprecated/removed across 2023–Jan 2026). Do not add new markup for these types.
- **`FAQPage` (Rich Results Retired May 7, 2026)**:
  Google stopped generating FAQ rich results for **all** sites (including government and health domains) on May 7, 2026 and sunsetted Search Console FAQ reporting. Retaining valid `FAQPage` markup causes **no penalty** and can remain strictly as semantic Q&A structure, but never promise or audit for FAQ rich snippets.
- **`Course` (Rich Results Retired Sep 2025)**:
  Course Info rich result reporting was removed; keep only for general schema.org semantics.
- **Policy rule**: Never fabricate `AggregateRating`, `Review`, prices, or stock availability that are not visibly rendered on the page.

---

## Validation Protocol

Run the built-in validator and verify zero errors before deploying:

```bash
seo-engine schema <URL> --json
seo-engine schema <URL> --fail-on critical --json   # CI gate (exit code 3 on errors)
```

New files written through Antigravity are additionally gated by the PostToolUse lint hook (`hooks/schema_linter.sh`), which blocks placeholder values and hard-deprecated types at edit time. Windows users can wire `hooks/schema_linter.ps1` into `hooks.json` (see the README's "Hooks" section).
