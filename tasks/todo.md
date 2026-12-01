# Antigravity SEO Roadmap

Active and upcoming roadmap items. For completed build history (Phases 1–16, Phase 22 staff-review remediation & international text layer, and the 2026-09-29 crawl/sitemap follow-ups), see [docs/CHANGELOG.md](../docs/CHANGELOG.md).

## Active & Upcoming Phases

- [x] **Phase 17 — Deslop & Authenticity Engine** (`internal/audit/deslop.go`, `seo-engine deslop` CLI, `seo-deslop` skill + canonical ecosystem rules & references)
- [ ] **Phase 18 — Persistent Project Memory** (`internal/context/store.go`, `seo-engine context` CLI, `seo-project-setup` skill)
- [ ] **Phase 19 — Specialized Workflows** (`seo-coach`, `seo-link-prospecting`, `seo-competitive-landscape` skills)
- [ ] **Phase 20 — GA4 & DataForSEO Integration** (`internal/api/ga4.go` with Google JWT, `internal/api/dataforseo.go`, CLI commands)
- [ ] **Phase 21 — Verification Suite & Attribution-Free Release**

## Performance & Engine Follow-Ups

- [ ] **Large-sitemap crawl memory footprint**: A `crawl` with the sitemap check enabled on a very large site (~950k URLs) peaks at ~420 MB RSS and takes ~29 s, versus ~10 s with `--no-sitemap`. Consider lowering the default `--max-sitemaps` in `crawl`, or storing only URL keys instead of full entries.
