# Antigravity SEO & GEO Suite

An SEO and Generative Engine Optimization (GEO) suite for **Google Antigravity**, powered by Go.

> [!NOTE]
> **Lineage**: Inspired by [`claude-seo`](https://github.com/AgriciDaniel/claude-seo) by Daniel Agrici. Antigravity SEO replaces Python/Playwright runtimes with a single Go binary (`seo-engine`) and native agent tools (`search_web`, `read_url_content`).

---

## Why Antigravity SEO

- **Small pure-Go binary**: `seo-engine` ships as a single standalone executable (deps: `golang.org/x/net`, `golang.org/x/text`, `github.com/go-pdf/fpdf`) with zero Python venvs, pip dependencies, or headless browser daemons.
- **Native grounding**: Live Google SERP intelligence and page content extraction use Antigravity's built-in `search_web` and `read_url_content` tools — no paid third-party MCP subscriptions required.
- **Built-in GSC, A4 PDF, and i18n**: Native RSA/PKCS8 JWT authentication for Google Search Console, keyless Common Crawl CDX lookups, CJK-safe A4 PDF reports via `fpdf`, and script-aware international text auditing.
- **Multi-tier subagent crawls**: Orchestrator skills fan out routine page checks to fast, low-cost `flash_lite` / `flash` subagents while reserving reasoning models for synthesis, E-E-A-T, and GEO evaluation.
- **Canonical ecosystem rules**: Deprecated/supported schema types, AI crawler taxonomies, and Core Web Vitals thresholds are embedded in `seo-engine rules` and paired with dated, source-cited references.

For a point-in-time token cost and model comparison snapshot, see [docs/BENCHMARKS.md](docs/BENCHMARKS.md). For release and build history, see [docs/CHANGELOG.md](docs/CHANGELOG.md).

---

## Architecture

```mermaid
flowchart LR
    User([User]) --> Skills["23 Antigravity Skills\nAudit • Schema • Content • Deslop • GEO • Backlinks"]
    Skills --> Engine["Go Engine (seo-engine)\nFast audits, crawler, rules, GSC, & PDF generation"]
    Skills --> Native["Native Grounding\nsearch_web & read_url_content"]
    Engine --> Output["Deliverables\nCLI • JSON • Enterprise A4 PDF"]
```

---

## Installation

### One-Line Install (Recommended)

**macOS / Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/angelotc/antigravity-seo/main/install.sh | bash
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/angelotc/antigravity-seo/main/install.ps1 | iex
```

Installs the plugin to `~/.gemini/config/plugins/antigravity-seo` and symlinks `seo-engine` into `~/.local/bin` (created if missing; the installer warns if that directory isn't on your `PATH`).

By default the installer fetches a pinned release version (matching this checkout's `plugin.json`) rather than `releases/latest`, and verifies the downloaded binary's SHA256 against that release's `SHA256SUMS.txt` before installing it — the install aborts on a checksum mismatch. Override the version with `SEO_ENGINE_VERSION` (`$env:SEO_ENGINE_VERSION` on Windows):

```bash
SEO_ENGINE_VERSION=2.2.0 bash install.sh
```

### Install from Source

```bash
git clone https://github.com/angelotc/antigravity-seo.git
cd antigravity-seo
bash install.sh          # On Windows: powershell -ExecutionPolicy Bypass -File install.ps1
```

Verify anytime with:
```bash
seo-engine doctor
```

---

## Commands

| Command | Purpose |
|---|---|
| `headers <url>` | HTTP status, redirect chains, X-Robots-Tag, TTFB |
| `audit <url>` | On-page technical + schema audit |
| `page <url>` | Deep audit (technical + schema + images + content + hreflang) |
| `report <url>` | Executive HTML or native A4 PDF report (`--pdf`) |
| `schema <url>` | JSON-LD validation vs Google Rich Results (14+ types) |
| `images <url>` | Alt coverage, dimensions, CLS, formats, lazy loading |
| `content <url>` | Word count, headings, E-E-A-T signals, answer blocks |
| `deslop <url>` | Content authenticity & AI-slop heuristic audit (clichés, burstiness, repetition, E-E-A-T evidence signals) |
| `hreflang <url>` | BCP47 codes, x-default, self-reference, duplicates |
| `llms <url>` | `/llms.txt` and `/llms-full.txt` AI discovery audit |
| `crawl <url>` | Site-wide crawl audit: broken links, redirects, duplicate titles/content, canonicals, hreflang reciprocity, sitemap coverage and orphans (`--max-pages`, `--fail-on`) |
| `sitemap <url>` | Sitemap validation: follows sitemap indexes, auto-discovers from a site root, samples URLs across child sitemaps (or `sitemap generate <url>`) |
| `robots <url>` | Robots.txt directives and AI crawler access policies |
| `rules` | Print the embedded canonical ecosystem rules catalog (deprecated/supported schema types, AI crawler taxonomy, CWV thresholds) |
| `drift <url>` | Change monitoring: `baseline`, `compare`, `history` |
| `backlinks <domain>` | Free Common Crawl capture index — the domain's own archived URLs, not inbound links |
| `gsc query\|inspect` | Google Search Console Search Analytics and URL Inspection |
| `psi <url>` / `crux <url>` | PageSpeed Insights and Chrome UX Report field data |
| `indexnow <url...>` | Instant submission to Bing, Yandex, Seznam, and Naver |

All commands support `--json`; with it, errors are also JSON on stdout (`{"error":{"command","message","hint"}}`). Core audit features are 100% keyless.

**Exit codes** (for CI gating with `--fail-on critical|warning` on `headers`, `audit`, `page`, `report`, `schema`, `images`, `content`, `deslop`, `hreflang`, `crawl`, and `drift compare --fail-on change`): `0` success · `1` error · `2` invalid flag · `3` `--fail-on` threshold met.

---

## Skills (23)

- **Orchestration (3)**: `seo`, `seo-audit`, `seo-page`
- **Technical, Content & Authenticity (10)**: `seo-technical`, `seo-content`, `seo-deslop`, `seo-schema`, `seo-geo`, `seo-images`, `seo-hreflang`, `seo-drift`, `seo-backlinks`, `seo-gsc-ops`
- **Search & Local (4)**: `seo-local` *(includes Map Pack & GBP)*, `seo-ecommerce`, `seo-cluster`, `seo-sxo`
- **Strategy & Maintenance (6)**: `seo-plan`, `seo-programmatic`, `seo-competitor-pages`, `seo-content-brief`, `seo-flow`, `seo-ecosystem-sync`

Skills share a dated, source-cited ecosystem knowledge layer in `skills/seo/references/` (Google Search changelog, schema status, crawlers & bots, and QRG/spam policies) kept current via `seo-ecosystem-sync` and `seo-engine rules --json`.

The plugin also includes a **PostToolUse schema hook** — see [Hooks](#hooks) below.

---

## Hooks

`hooks.json` registers a PostToolUse schema quality gate (`hooks/schema_linter.sh`) that validates JSON-LD on file writes: it **blocks** (exit 2) placeholder values and deprecated schema types, and **warns** on invalid JSON or a missing `@context`/`@type`. The hook's `matcher` fires on both Antigravity IDE (`write_to_file`, `replace_file_content`, `multi_replace_file_content`) and Antigravity CLI (`write_file`, `edit_file`) write tools. It never blocks an edit because of an engine problem — a missing, wrong-arch, or crashing `seo-engine` binary always falls through to `{}` / exit 0.

**Windows**: `hooks.json` has no field for an OS-specific command, so it always shells out to the bash script above. A `hooks/schema_linter.ps1` counterpart ships with the same contract but is **not wired in automatically** — if your shell can't run Bash (no WSL/Git Bash on `PATH`), edit `hooks.json` and repoint `command` at it:

```json
"command": "powershell -NoProfile -ExecutionPolicy Bypass -File ./hooks/schema_linter.ps1"
```

---

## International Text Support

The engine measures and audits pages on their own terms instead of assuming space-delimited Latin text everywhere:

- **Script-aware content metrics** (`internal/textutil`): classifies page text by script (Latin, CJK, Hangul, or other non-space-delimited scripts like Thai/Lao/Khmer) and switches word-count vs. character-count measurement accordingly, so a Japanese or Chinese page isn't scored as "thin content" by a word-splitting heuristic that doesn't apply to it.
- **Display-width title/description limits**: SERP snippet-length checks account for full-width CJK/Hangul glyphs rendering roughly twice as wide as Latin characters, instead of a flat character-count cutoff.
- **Unicode URL normalization** (`internal/urlnorm`): canonical/hreflang comparison and crawl dedupe resolve IDN hosts to punycode, normalize percent-encoding, and strip default ports — so `例え.jp` and `xn--r8jz45g.jp` compare equal.
- **Charset decoding**: non-UTF-8 encodings (Shift_JIS, EUC-JP) are decoded before parsing so byte-level mojibake doesn't corrupt text audits on pages that declare a legacy Japanese charset.

---

## Antigravity Integration

This plugin targets **Google Antigravity** only. Skills drive the engine through Antigravity's `run_command` (`seo-engine <command> [options] <url> --json`) with no MCP middleware, and ground SERP/page research in Antigravity's native `search_web` and `read_url_content` tools. The installer puts `seo-engine` on your `PATH`.

---

## Upstream Parity vs [claude-seo](https://github.com/AgriciDaniel/claude-seo)

| Upstream Capability | Antigravity SEO Implementation |
|---|---|
| Runtime & Doctor | ✅ Pure Go runtime; zero Python venv |
| Audits (Technical, Schema, Content, Deslop, Images, Hreflang) | ✅ Fast engine commands + 23 specialized skills |
| Sitemap Generator | ✅ Built-in crawler: `sitemap generate` |
| Schema Quality Gate | ✅ PostToolUse hook on Antigravity's IDE & CLI write tools (bash); PowerShell script ships but needs manual wiring on Windows |
| Drift Tracking | ✅ Dependency-free JSON snapshot store (no SQLite) |
| Search Console (GSC) | ✅ Native RSA JWT service account exchange |
| Backlink Analysis | ✅ Free Common Crawl CDX index query |
| PDF Reporting | ✅ Pure Go A4 PDF engine (`fpdf`), no external renderer required |
| SERP Grounding | ✅ Native Antigravity `search_web` (no paid MCP accounts needed) |
| SPA JavaScript Rendering | 🔁 Delegated to Antigravity's native browser tools |

---

## License

MIT — see [LICENSE](LICENSE).
