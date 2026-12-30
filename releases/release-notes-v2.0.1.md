## PPHLX Compiler v2.0.1 Release Notes

**Release Date:** 2026-12-30

### Highlights
- **Native `.md` and `.mdhx` Markdown Compilation Engine (`markdown.go`)**
  - 100% pure-Go, zero-dependency Markdown compiler supporting YAML frontmatter (`---`), deduplicated heading slug `id`s and `headings[]` TOC extraction, fenced code blocks with `title="..."` and `{1,3-4}` line highlights, container directives (`:::note`, `:::tip`, `:::caution`, `:::warning`, `:::danger`, `:::info`, custom `:::kind[Title]`), blockquotes, nested ordered/unordered and GFM task lists, aligned pipe tables, horizontal rules, inline code, links, images, autolinks, emphasis, and strikethrough.
  - **Safe plain `.md` mode**: no `@import`, no component expansion, and strict PHP tag escaping (`<?` / `?>` rendered as literals).
  - **Extended `.mdhx` mode**: supports `@import`, PascalCase `.pphx`/island components (with recursive Markdown parsing inside block slots), `{| ... |}` / `{|= ... |}` PHP expressions, and `<style>`/`<script>` extraction while stashing code fences and inline code until after template compilation.
  - **Frontmatter `layout:` wrapping**: compiles layout `.pphx` files first with a sentinel slot, interpolates frontmatter variables (preserving `{{PPHLX_CSS}}` / `{{PPHLX_JS}}`), and inserts the rendered body verbatim.
  - **Manifest & Sitemap integration**: emits `content-manifest.json` during `pphlx build` (with URLs matching disk `.html`/`.php` output), excludes `draft: true` pages from `sitemap.xml`, and serves live in-memory `/content-manifest.json` during `pphlx dev`.
  - **Index resolution & diagnostics**: `resolveSourceRootAndEntry` supports `index.mdhx` / `index.md`, `buildDependencyGraph` tracks `.mdhx` `@import` and frontmatter `layout:` dependencies, and `RunDiagnostics` checks local asset paths on `.md`/`.mdhx` plus `{|` balance and unimported components on `.mdhx`.
- **Beacon Official Documentation Template (`templates/beacon`)**
  - Registered `beacon` (`category: "docs"`) in `templates/template.json` alongside `minimal` and `spark`.
  - Includes `SplashLayout.pphx` and 3-column `DocsLayout.pphx` (collapsible sidebar groups, active pill, right-hand TOC, Prev/Next cards, `Ctrl+K`/`/` instant search, light/dark toggle), 7 reusable components (`CardGrid`, `Card`, `Steps`, `Tabs`, `TabItem`, `Since`, `ReadMore`), transparent geometric SVG logo and hero illustration, and 6 starter `.md`/`.mdhx` pages.

### Changed
- Standardized template `package.json` names across `beacon`, `minimal`, and `spark` by removing the `pphlx-` prefix, and bumped template `"pphlx"` dependencies to `2.0.1`.
- Updated `pphlx.wxs` MSI version to `2.0.1` and installer fallback tags (`install.ps1`, `install.sh`) to `v2.0.1`.
- Updated `main_test.go` version and generator signature checks to assert dynamically against `Version`.

### Fixed
- Escaped closing `?>` tags in plain `.md` output to prevent accidental PHP evaluation.
- Stashed fenced code blocks and inline code during `.mdhx` compilation so literal `{| ... |}` examples never execute as PHP, while keeping heading slugs and excerpts clean.
- Updated `splitTableRow` to honor escaped `\|` pipes and backtick spans inside Markdown tables.
- Aligned `content-manifest.json` page URLs with emitted `.html`/`.php` extensions and stripped extensions during dev route lookup so links behave identically across `dev`, `preview`, and static hosting.

### SHA256 Checksums
| Artifact | SHA256 |
|---|---|
| `pphlx-darwin-amd64.tar.gz` | `eab606eafe442132608666d3af4f65e5d132e7d42536ec5c6b35b85bb62546a6` |
| `pphlx-darwin-arm64.tar.gz` | `a61e524b063d0e12dd7c3b320618579a4f05324a0c2e760ee13294f2e5db1ac2` |
| `pphlx-linux-amd64.tar.gz` | `1ec9193115d013ea8ce9d4ec7ad397d662d57e02b86e84c3ef41d4937c51b3a3` |
| `pphlx-linux-arm64.tar.gz` | `ab3ea1dd0c8b0bac521868bc1d56be4c654f65824fc31fbbbea81467b5fa97f6` |
| `pphlx-windows-amd64.zip` | `19ae8671471ae572c1ad6e975404f1b303bfdfd125553594755d04614dd118a1` |
| `pphlx.msi` | `a903848f219e0986f1383e209564ad3427206556e152d87e6e99733aed673f60` |
