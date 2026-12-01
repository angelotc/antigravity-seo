# Changelog

All notable milestones and historical build phases for `antigravity-seo` are documented here. For active and upcoming roadmap items, see [tasks/todo.md](../tasks/todo.md).

---

## Unreleased

### Added
- **Unified embedded rules catalog** (`internal/rules/catalog.json`) + `seo-engine rules` CLI — single canonical source of truth for deprecated/supported schema types, AI crawler taxonomy, and Core Web Vitals thresholds.
- **Deslop & authenticity audit engine** (`internal/audit/deslop.go`, `seo-engine deslop`) — heuristic detection for AI clichés, sentence burstiness, repetition, and E-E-A-T evidence signals, with `--fail-on` CI gating support.
- **Shared ecosystem reference layer** (`skills/seo/references/`): Google Search changelog, schema status, crawlers & bots, and QRG & spam policies — dated and verified against 2025–2026 primary sources.
- **3 new skills**: `seo-ecosystem-sync`, `seo-gsc-ops`, and `seo-deslop`.

### Changed
- **Skills reorganization (23 skills total)**: merged `seo-maps` into `seo-local`; deepened core skills and clarified orchestrator boundaries across `seo`, `seo-audit`, and `seo-page`.
- **Harness & CLI compatibility**: `hooks.json` now matches both Antigravity IDE (`write_to_file`, `replace_file_content`, `multi_replace_file_content`) and CLI (`write_file`, `edit_file`) write tools; `rules/AGENTS.md` documents CLI fallbacks when `read_url_content` is unavailable; `seo-drift` makes Memex optional.
- **Documentation hygiene**: moved the dated September 2026 model/pricing comparison out of `README.md` into [docs/BENCHMARKS.md](BENCHMARKS.md); archived historical build logs into `docs/CHANGELOG.md`.

---

## 2026-09-29 — UX, Crawl & Sitemap Review Follow-ups

Source: UX/functionality review (CLI hands-on + engine + skills passes), plus narrowing the plugin to Antigravity-only.

### Agent-Facing Correctness (`cmd/seo-engine`, `internal/api`)
- **PSI**: fixed query parameter assembly (`q.Add`, not `q.Set`) so all 4 Lighthouse categories are requested.
- **CrUX**: matched the documented API response shape (`percentiles` object, p75 number or string, history `percentilesTimeseries.p75s` with nulls); origin detection accepts `/`; 404 returns `no_data` with exit 0 instead of an error.
- **Structured `--json` errors**: every `fatal` emits `{"error":{"command","message","hint"}}` on stdout when `--json` is set; Google API errors are summarized to a single line.
- **Clean stdout**: `report` progress banner moved to stderr; help text aligned with the actual default filename.
- **CI exit-code contract**: `--fail-on critical|warning` exits `3` on issue-producing commands (`headers`, `audit`, `page`, `report`, `schema`, `images`, `content`, `hreflang`, `crawl`), and `drift compare --fail-on change` exits `3`; `lint-schema-file <missing>` exits `1` (hook stdin mode unchanged). Exit codes documented in usage (`0` ok, `1` error, `2` flag/usage, `3` gate tripped).

### Sitemap Library (`internal/crawler/sitemap.go`)
- Follows `<sitemapindex>` trees with bounded concurrency, `--max-sitemaps` cap, depth limit of 3, cycle guard, per-child counts/errors (summarized in one line when capped), and a `complete` flag.
- Auto-discovers sitemaps for a bare domain or HTML URL: `robots.txt` `Sitemap:` → `/sitemap.xml` → `/sitemap_index.xml`.
- Detects gzip via magic bytes; clearly rejects non-200 and HTML responses; allows up to 52 MB sitemap bodies.
- Spreads `sample_urls` round-robin across child sitemaps and evenly within each child; health-checks the same sample; clamps `--limit` to 100; counts `total_urls` past the 200k storage cap.

### Site Crawl Audit (`seo-engine crawl`, `internal/audit/site.go`)
- Refactored into an options-based `Crawl` core with deterministic batch ordering (`CrawlSite` wraps it so `sitemap generate` is unchanged); robots matching includes query strings.
- Cross-page checks: broken internal links, internal redirects and redirect chains, missing/duplicate titles, descriptions, and content, canonical targets (skipping noindex source pages), hreflang return links and dead targets, sitemap coverage and orphans (gated on crawl/sitemap completeness), click depth, and robots-blocked links.
- Treated HTTP `503` as blocked/unverified in both `crawl` and sitemap health checks via shared `crawler.UnverifiedStatus`.
- Wired `crawl` into `seo-audit`, `seo`, and `seo-technical`.

### Integration Fixes & Scope
- Fixed a data race in `SafeClient.Fetch` by guarding `httptrace` timing state with a mutex.
- Narrowed docs, `hooks.json` matcher, and `seo-schema` strictly to Google Antigravity (removed Claude Code, OpenCode, and Codex references).

---

## Phase 22 — Staff-Review Remediation & International Text Layer

Source: external staff review (verified item-by-item) + independent review additions.

### Packaging & Honesty (P0)
- Untracked prebuilt `bin/seo-engine` binary and added `.gitignore`.
- Single-sourced version via `-ldflags -X` with a CI version-consistency check; standardized on Go 1.26 across the repo.
- Truth pass across `README.md` and `marketplace.json` (actual dependency list, removed speculative latency claims, documented `--json` caveats, clarified `backlinks` as Common Crawl capture index, documented hook behavior).
- Removed dead WeasyPrint/Chromium PDF runner and updated `--pdf` help text.

### Audit Correctness & Internationalization (P1)
- Added `internal/textutil`: script detection (Latin, CJK, Hangul, Thai/Lao/Khmer), script-aware word vs. character counts, reading time and thin-content thresholds, display-width title/description SERP limits, NFKC whole-word/CJK keyword matching, and rune-safe truncation.
- Added `internal/urlnorm`: canonical/hreflang normalization and crawl deduplication across IDN punycode, percent-encoding, default ports, and tracking parameters.
- Fetch path decodes non-UTF-8 charsets (`Shift_JIS`, `EUC-JP` → UTF-8), flags response truncation, and records per-hop timings.
- Threaded `FinalURL` through `report` and crawler; merged `Headers.Issues` (including `X-Robots-Tag: noindex` and 4xx/5xx catch-all) into report scoring.
- Robots & crawler: seed URL check, 5xx → disallow-all, `Crawl-delay` enforcement, `X-Robots-Tag`/`none` noindex exclusion from sitemaps, and separating 401/403/429 from broken links in sitemap health.
- Fixed drift keys (no longer lowercases paths, with legacy-key fallback) and stopped TTFB noise from flipping `Changed`; labeled/sorted CrUX history; rounded Lighthouse scores.
- Schema & link fixes: placeholder penalty per block, `offers` array handling, protocol-relative links, anchors, multi-node `<title>`, and deterministic hreflang ordering.
- CJK-safe native PDF: embedded `M PLUS 1p` (OFL) font so Latin + Japanese render natively with rune-safe truncation (binary grew ~13 MB → ~18 MB).

### Security & Installers (P2)
- Installers (`install.sh`, `install.ps1`) pin releases to `plugin.json` version, verify SHA256 against `SHA256SUMS.txt`, and create `~/.local/bin` if missing.
- Hardened SSRF protection: dials the validated IP directly and validates targets when proxied.
- Moved Google API key to the `X-goog-api-key` header; redacted IndexNow keys from `--json` output; SHA-pinned GitHub Actions in CI.
- Hook scripts preserve engine stderr so block reasons surface cleanly and always fail open (`{}` / exit 0) if `seo-engine` is missing or broken.

*Deferred from Phase 22 P3*: `--fail-on` and `--limit` clamp were shipped in the 2026-09-29 follow-up; GSC token cache and HTML-first report remain deferred.

---

## Phases 1–16 — Initial Parity Build & Pure CLI Architecture

Built `antigravity-seo` from initial prototype (~25% parity with `claude-seo` v2.3.1) into a standalone pure-Go CLI suite:

- **Phase 1 (Ops Layer)**: `setup`/`doctor` subcommands, `install.sh`, `uninstall.sh`, `LICENSE`, `plugin.json` `2.0.0`.
- **Phase 2 (Schema Hook)**: `lint-schema-file` subcommand + PostToolUse schema quality gate blocking placeholders and deprecated types.
- **Phase 3 (Core Bug Fixes)**: Rewrote `robots.txt` parser (fixed user-agent group leakage, Allow/Disallow longest-match precedence, `*`/`$` wildcards, `Crawl-delay`, per-bot attribution) and expanded schema type coverage.
- **Phase 4 (Deep Page Audits)**: Added `images`, `content`, `hreflang`, `llms`, and `page` deep-audit commands with unit tests.
- **Phase 5 (Sitemaps & Drift)**: Added `sitemap generate` and dependency-free JSON drift tracking (`baseline`, `compare`, `history`).
- **Phase 6 (Key-Based Integrations)**: Added `psi`, `crux`, and `indexnow` with graceful keyless fallbacks.
- **Phase 7–8 (Skills & Docs)**: Expanded from 6 to 21 skills; rewrote `README.md` with upstream parity matrix.
- **Phase 9 (OS-Agnostic Pass)**: Per-OS data directories (XDG / `~/Library` / `%LOCALAPPDATA%`), `install.ps1`/`uninstall.ps1`, PowerShell lint hook, de-hardcoded paths, and flags-anywhere `parseFlags` (fixing `--json` after positional URLs).
- **Phase 10 (Website-Agnostic Pass)**: Neutral `Accept-Language`, de-branded CLI examples, and multi-vertical schema templates.
- **Phase 11 (Google Search Console)**: Native Go RSA/PKCS8 JWT service-account auth with `gsc query` (Search Analytics) and `gsc inspect` (URL Inspection).
- **Phase 12 (HTML & PDF Reports)**: Executive scorecard HTML report and native Go A4 PDF generator (`fpdf`).
- **Phase 13 (Common Crawl Backlinks)**: Keyless Common Crawl CDX capture index lookup (`seo-engine backlinks <domain>`).
- **Phase 14–15 (Skills Alignment & Verification)**: Aligned all 21 skills with engine commands and verified cross-compilation (`linux/amd64`, `darwin/arm64`, `windows/amd64`).
- **Phase 16 (Pure Shell / CLI Conversion)**: Removed `serve-mcp`, `internal/mcp`, and third-party `adapters/`; standardized on 100% direct CLI shell execution via `seo-engine`.
