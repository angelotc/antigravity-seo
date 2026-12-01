---
name: seo-ecommerce
description: E-commerce SEO — product and listing schema validation, category optimization, feed readiness, and marketplace intel. Use for online store, product page, or feed questions.
---

# E-Commerce SEO

Optimizes product detail pages (PDPs), variant architecture, category/faceted navigation, merchant feeds, and e-commerce structured data.

- **Schema status reference**: `skills/seo/references/schema-status.md`
- **Content & review policy reference**: `skills/seo/references/qrg-and-spam-policies.md`

---

## 1. Product & Variant Schema (Engine-Verified)

```bash
seo-engine schema <product-url> --json
seo-engine schema <product-url> --fail-on critical --json
```

The engine validates `Product` for `name`, `image`, and `offers` (`price`/`lowPrice`, `priceCurrency`). Also verify:
- **Core merchant fields**: `availability`, `itemCondition`, `sku` / `gtin13`, `brand`, `shippingDetails`, and `hasMerchantReturnPolicy` (`MerchantReturnPolicy`).
- **Product variants**: Use `ProductGroup` with `variesBy` and `hasVariant` (linking each variant `Product` with its own SKU/price/availability) and a clear canonical strategy per variant URL.
- **Reviews**: Include `aggregateRating` / `review` **only** with genuine, visible customer reviews (never fabricate or syndicate hidden review counts).

---

## 2. Category Pages & Faceted Navigation

- **Category copy**: Concise, useful intro or buying guidance (100–200 words) plus structured product comparison cues — avoid bloated walls of boilerplate SEO text pushed below the footer.
- **Faceted navigation crawl control**: Allow crawl/indexation only on high-demand single-facet combinations (e.g., `/running-shoes/waterproof`); block or `noindex` infinite multi-facet/sort/price parameter combinations. Verify with `seo-engine robots <site-url> --json` and `seo-engine headers <facet-url> --json`.
- **Pagination**: Use self-referencing canonicals on each paginated URL (`?page=2` canonicalizes to `?page=2`, never to page 1) and ensure crawlable `<a href>` pagination links in raw HTML.

---

## 3. Feed Readiness & Parity

Check Merchant Center / Shopping feed parity per product:
- Exact price, currency, and stock availability match between rendered PDP, JSON-LD `offers`, and product feed.
- High-resolution product images (`>= 3` angles, explicit width/height via `seo-engine images <product-url> --json`).
- Publicly linked and schema'd shipping & returns policies (`MerchantReturnPolicy`), plus regulatory labels (e.g., EU energy labels) where required.

---

## 4. Validation & Competitor SERP Intel

- Run CI/template quality gates across sample PDPs and categories:
  ```bash
  seo-engine page <product-url> --fail-on warning --json
  seo-engine crawl <store-url> --max-pages 100 --fail-on critical --json
  ```
- Run `search_web` on top commercial queries to inspect product grids, merchant annotations, price drops, and review stars. Audit a top-ranking competitor PDP with `seo-engine page <competitor-url> --json` and diff schema, copy depth, and internal links against yours.
