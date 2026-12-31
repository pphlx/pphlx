# Changelog

All notable changes to the **PPHLX Compiler Core** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.0.2] - 2027-01-02

### Fixed
- **Dev Server `public/index.php` Front-Controller Fallback (`pphlx dev`)**:
  - Added a shared `runPhpCgi` helper in `startDevServerAndWatcher` that routes unmatched clean URLs and root `/` (when no `.pphx`/`.mdhx`/`.md` entry template exists) to `public/index.php` via `php-cgi`, acting like Apache `RewriteRule` / Nginx `try_files $uri /index.php?$query_string`.
  - Standardized `DOCUMENT_ROOT=<project>/public` and `SCRIPT_NAME=/index.php` for both direct `/index.php` requests and clean-URL fallbacks while preserving `DOCUMENT_ROOT=<projectDir>` for standalone physical `.php` scripts (e.g. `src/api/*.php`).
  - Switched the root-route check from backslash-sensitive `reqPath` to normalized `cleanReq` so `/index.php` and `/index.html` match reliably on Windows.
  - Set `Content-Type: text/plain; charset=utf-8` before `WriteHeader(500)` on `php-cgi` discovery errors so the header is no longer silently dropped.

---

## [2.0.1] - 2026-12-30

### Added
- **Native `.md` and `.mdhx` Markdown Compilation Engine (`markdown.go`)**:
  - 100% pure-Go, zero-dependency Markdown compiler supporting YAML frontmatter (`---`), deduplicated heading slug `id`s and `headings[]` TOC extraction, fenced code blocks with `title="..."` and `{1,3-4}` line highlights, container directives (`:::note`, `:::tip`, `:::caution`, `:::warning`, `:::danger`, `:::info`, custom `:::kind[Title]`), blockquotes, nested ordered/unordered and GFM task lists, aligned pipe tables, horizontal rules, inline code, links, images, autolinks, emphasis, and strikethrough.
  - **Safe plain `.md` mode**: no `@import`, no component expansion, and strict PHP tag escaping (`<?` / `?>` rendered as literals).
  - **Extended `.mdhx` mode**: supports `@import`, PascalCase `.pphx`/island components (with recursive Markdown parsing inside block slots), `{| ... |}` / `{|= ... |}` PHP expressions, and `<style>`/`<script>` extraction while stashing code fences and inline code until after template compilation.
  - **Frontmatter `layout:` wrapping**: compiles layout `.pphx` files first with a sentinel slot, interpolates frontmatter variables (preserving `{{PPHLX_CSS}}` / `{{PPHLX_JS}}`), and inserts the rendered body verbatim.
  - **Manifest & Sitemap integration**: emits `content-manifest.json` during `pphlx build` (with URLs matching disk `.html`/`.php` output), excludes `draft: true` pages from `sitemap.xml`, and serves live in-memory `/content-manifest.json` during `pphlx dev`.
  - **Index resolution & diagnostics**: `resolveSourceRootAndEntry` supports `index.mdhx` / `index.md`, `buildDependencyGraph` tracks `.mdhx` `@import` and frontmatter `layout:` dependencies, and `RunDiagnostics` checks local asset paths on `.md`/`.mdhx` plus `{|` balance and unimported components on `.mdhx`.
- **Beacon Official Documentation Template (`templates/beacon`)**:
  - Registered `beacon` (`category: "docs"`) in `templates/template.json` alongside `minimal` and `spark`.
  - Includes `SplashLayout.pphx` and 3-column `DocsLayout.pphx` (collapsible sidebar groups, active pill, right-hand TOC, Prev/Next cards, `Ctrl+K`/`/` instant search, light/dark toggle), 7 reusable components (`CardGrid`, `Card`, `Steps`, `Tabs`, `TabItem`, `Since`, `ReadMore`), transparent geometric SVG logo and hero illustration, and 6 starter `.md`/`.mdhx` pages.

### Changed
- Standardized template `package.json` names across `beacon`, `minimal`, and `spark` by removing the `pphlx-` prefix, and bumped template `"pphlx"` dependencies to `2.0.1`.
- Updated `pphlx.wxs` MSI version to `2.0.1` and installer fallback tags (`install.ps1`, `install.sh`) to `v2.0.1`.

### Fixed
- Escaped closing `?>` tags in plain `.md` output to prevent accidental PHP evaluation.
- Stashed fenced code blocks and inline code during `.mdhx` compilation so literal `{| ... |}` examples never execute as PHP, while keeping heading slugs and excerpts clean.
- Updated `splitTableRow` to honor escaped `\|` pipes and backtick spans inside Markdown tables.
- Aligned `content-manifest.json` page URLs with emitted `.html`/`.php` extensions and stripped extensions during dev route lookup so links behave identically across `dev`, `preview`, and static hosting.

---

## [2.0.0] - 2026-12-23

### Added
- **Native Desktop Build Engine (`--target desktop`)**:
  - Configurable `output.desktop` block in `pphlx.config.mjs` / `.cjs` / `.json`: `title`, `width`, `height`, `appName`, `icon`, and `runtime: 'static' | 'php'` (plus `output.goos` / `output.goarch` and `--env` profile overrides).
  - Pure-Go **Windows PE `.rsrc` icon embedding** (`winres.go`): generates COFF `.syso` (`RT_ICON` + `RT_GROUP_ICON`) with zero external tools (`rc.exe` / `windres`). Embeds `.ico` directly and auto-converts `.png` into multi-size (`16`, `32`, `48`, `256` px) PNG-in-ICO frames, with fallback order `output.desktop.icon` → `public/favicon.ico` → `public/favicon.png` → `dist/favicon.ico` → `dist/favicon.png`. Rejects `.svg` with an actionable warning.
  - **Per-Monitor DPI Awareness v2** (`SetProcessDpiAwarenessContext` with `shcore` / `SetProcessDPIAware` fallback) for crisp text, SVG icons, title bars, and native Open/Save dialogs on `125%`, `150%`, and `4K` displays.
  - Writable WebView2 `DataPath` under `os.UserCacheDir()/pphlx-desktop/<appName>` so installed apps in read-only directories initialize reliably.
  - Full `pphlx.desktop.window.minimize()` and `maximize()` bindings on Windows (`ShowWindow` / `IsZoomed`).
- **Framework Identity Signature**:
  - Automatically injects `<!-- Built with PPHLX v2.0.0 · https://pphlx.org -->` after `<!DOCTYPE html>` and `<meta name="generator" content="PPHLX v2.0.0">` before `</head>` (opt-out with `generator: false`; skipped for `blade` and `twig`; preserves leading `<?php` blocks).
- **Full `php-cgi` (`net/http/cgi`) Runtime Router**:
  - Extracts embedded assets to a temp docroot on startup and routes `/` to `index.html` (or `index.php` fallback) in both `standalone` and `desktop` (`runtime: 'php'`), enabling `$_GET`, `$_POST`, sessions, cookies, redirects, and `include`/`require`.

### Fixed
- `desktop` static mode now emits `.html` instead of `.php` (zero PHP required on user machines) and compiles Windows GUI apps with `-H=windowsgui -s -w` (no CMD console flash).
- Temp-staged `desktop` and `standalone` builds prevent stray `desktop_main.go` / `standalone_main.go` files and accidental self-embedding.
- Updated `build-release.ps1` to compile `.` (including `winres.go`), `pphlx.wxs` MSI version to `2.0.0`, and installer fallback tags to `v2.0.0`.
- Fixed MCP `protocolVersion` to use spec date `"2025-03-26"` instead of `time.Now()`.
- Cleaned empty leftover `templates/minimal/components` and `templates/minimal/layouts` directories.

---

## [1.1.9] - 2026-09-14

### Added
- **Native PHP CGI Dev Server Execution (`pphlx dev`)**:
  - Full dynamic execution of `.php` backend scripts and API endpoints via `php-cgi` during local development, supporting HTTP redirects (`Location:` headers), sessions (`PHPSESSID`), cookie persistence, and JSON responses.
  - Automatic cross-platform discovery of `php-cgi` across system `PATH` and standard platform installation directories.
  - Clean extensionless routing for PHP endpoints (e.g. `/api/users` dynamically resolves and executes `src/api/users.php`).
  - Automatic environment variable inheritance from project `.env` files into CGI child processes.
  - Built-in source code protection, preventing raw `.php` files from being served as downloadable static assets.

---

## [1.1.8] - 2026-09-05

### Added
- **Directives Compilation Engine (`set:html`, `set:text`, `is:raw`, `is:inline`)**:
  - Added support for `set:html` to dynamically bind unescaped HTML content (`<div set:html="$rawHtml"></div>` ➔ `<?php echo $rawHtml; ?>`).
  - Added support for `set:text` with automatic `htmlspecialchars` escaping to prevent XSS (`<span set:text="$escapedText"></span>` ➔ `<?php echo htmlspecialchars($escapedText); ?>`).
  - Added support for `is:raw` tags (`<pre is:raw>`, `<code is:raw>`), preserving internal code/template tokens as literal strings.
  - Added support for `is:inline` directives on `<style is:inline>` and `<script is:inline>` to keep them local to the component instead of bundling them into global CSS/JS bundles.

---

## [1.1.7] - 2026-07-31

### Fixed
- **Multi-Platform Binary Packaging Sync**: Fixed release workflow cross-compilation pipeline to ensure macOS (ARM64/AMD64), Linux (ARM64/AMD64), and Windows binaries packaged inside distribution submodules are synchronized with the compiler version (`v1.1.7`).
- **MCP ServerInfo Version & Protocol Date**: Fixed `pphlx mcp` initialization handler in `main.go` to dynamically return the central `Version` constant (`v1.1.7`) and dynamic release date format.

---

## [1.1.6] - 2026-07-30

### Fixed
- **SSG Deep Route Asset Path Traversal Invariant**: Fixed asset injection tag generation for `"target": "ssg"` builds. Injected `<link rel="stylesheet">` and `<script src="...">` tags now use root-absolute (`/assets/css/styles.css`, `/assets/js/bundle.js`) or configured `base` URL prefixed paths (`/subfolder/assets/...`), preventing 404 resource errors on deep subpages (e.g. `/pages/gradient/index.html`).
- **Non-Blocking Public & Static Asset Resolution**: Updated `RunDiagnostics` to inspect `public/`, `src/assets/`, and root project directories. Replaced fatal build halts (`[FATAL BUILD HALT]` / `os.Exit(1)`) with non-blocking diagnostic warnings, providing full developer flexibility for static or dynamically-loaded assets.
- **Root Directory Cleanup & Isolated Temp Config Storage**: Isolated temporary auto-generated Vite bundler configuration files into `.pphlx/pphlx.vite.config.mjs`, ensuring project root directories remain 100% clean.

### Added
- **Single Source of Truth Configuration (`pphlx.config.mjs` / `pphlx.config.cjs`)**: Added ESM and CJS JavaScript configuration support with Astro parity. Developers can define site URL, base path, build target, and Vite island plugins in a single configuration file without needing secondary `.vite.config.mjs` files.
- **Astro Parity Zero-Config Mode & Automatic Fallbacks**: Automatically assigns default settings (`srcDir: "src"`, `outDir: "dist"`, `base: "/"`, `output.target: "php"`) when fields are omitted or when running without a configuration file (`export default defineConfig({})`).
- **Dynamic Framework Plugin Auto-Detection**: Added automatic `package.json` inspection (`detectVitePlugins`) to auto-detect installed framework dependencies (`vue`, `svelte`, `solid-js`, `react`, `preact`) and dynamically import only installed plugins in zero-config mode.

---

## [1.1.5] - 2026-07-28

### Added
- **PPHLX Language Specification Standard (v1.0)**: Created formal language specification (`docs/SYNTAX_SPEC.md`) defining `.pphx` template structure, token semantics (`{|= $expr |}`, `{| $stmt |}`), island hydration directives (`client:load`, `client:visible`, `client:idle`), and asset injection invariants.
- **Universal Framework Source Extension Guard (`FrameworkSourceExtensions`)**: Defined explicit UI framework source extensions (`.jsx`, `.tsx`, `.vue`, `.svelte`, `.solid.jsx`, `.solid.tsx`, `.ts`, `.mts`, `.cts`, `.marko`, `.astro`) to automatically omit raw uncompiled framework source files from standalone `dist/` copying while preserving all non-code static assets (`.png`, `.svg`, `.css`, `.js`, `.pdf`, `.json`, `.wasm`) with exact tree hierarchy.
- **Recursive Import Dependency Graph Scanner (`buildDependencyGraph`)**: Enhanced Pass 1 graph construction to recursively traverse `@import` component dependency trees down to depth $N$, ensuring nested layout components (e.g. `Head.pphx` imported by `Layout.pphx`) are properly registered and suppressed from leaking into `dist/components/`.
- **Dev Server Direct Access Protection Pages**: Added dev mode HTTP 404 Developer Safeguard Pages returning clean styled notices when direct browser requests hit absorbed component modules, unattached framework source files, or `.pphlxignore` paths.
- **Zero-Allocation `fmt.Appendf` HTTP Responses**: Optimized dev server HTTP error writing by replacing `[]byte(fmt.Sprintf(...))` string allocations with zero-allocation `fmt.Appendf(nil, ...)` byte slice formatting.

### Fixed
- **Unlimited-Depth Recursive Component Compilation**: Updated `compilePage` to recursively compile imported `.pphx` template trees to any depth (`Page` ➔ `Layout` ➔ `Head` ➔ `Meta`), ensuring child components (e.g. `Head.pphx` extracted from `Layout.pphx`) expand correctly without leaving un-compiled tags.
- **Single & Double Quote `@import` Directive Support**: Updated `importRegex` to parse both single-quoted (`'...'`) and double-quoted (`"..."`) component import paths seamlessly.
- **Component Prop JSON Serialization Invariant**: Updated `renderJSComponent` to extract `{|= $expr |}` tag values and serialize them as `json_encode($expr)` inside island script tags (`window.pphlxProps[...] = {"title": <?php echo json_encode($reactTitle); ?>};`), ensuring valid JSON payload evaluation for React, Vue, Svelte, SolidJS, and Preact islands.
- **Preview / Start Smart Auto-Build Fallback**: Updated `pphlx preview` and `pphlx start` CLI commands to inspect `dist/`. If `dist/` is missing or empty, PPHLX automatically builds the project before starting the preview web server.
- **Synchronous Preview HTTP Web Server**: Refactored `pphlx preview` to run synchronously on the main thread, keeping the HTTP server running continuously until user termination (`Ctrl+C`).
- **Preview `index.php` Entry Point Resolution & Live PHP CLI Stream Evaluation**: Mapped `/` and `/index.php` HTTP requests in `preview` mode to `dist/index.php`, serving pages with `Content-Type: text/html; charset=utf-8` and evaluating backend PHP code blocks via local PHP CLI.
- **Windows Command-Line 32KB Argument Truncation via Stdin Pipe**: Updated dev server PHP evaluation to stream raw HTML through `cmd.Stdin` (`php -r "eval('?>'.file_get_contents('php://stdin'));"`), eliminating Windows 32KB command line argument string limits and preventing syntax errors on large HTML files.
- **`.pphlx/cache` Dev Mode Isolation**: Redirected dev mode Vite island compilation output to `.pphlx/cache/` (matching Astro's `.astro/cache` standard). Ensures production `dist/` is 100% untouched and never created during `npm run dev`.
- **Deterministic FNV-32a Island Container Hashing**: Replaced timestamp-based island IDs with deterministic FNV-32a component/framework hashing, keeping island container IDs consistent across page refreshes.
- **PHP Dev Server Terminal Error Logger**: Captured PHP CLI evaluation errors during `pphlx dev` and logged formatted stack trace alerts directly to the terminal console.
- **Single Source of Truth Compiler Helper (`CompilePageWithAssets`)**: Added `CompilePageWithAssets()` helper in `main.go` to unify template compilation and autonomous asset tag injection (`<script src="assets/js/bundle.js"></script>` and `<link rel="stylesheet" href="assets/css/styles.css">`) across both native CLI builds and browser WebAssembly.
- **Go WebAssembly Asset Tag Parity**: Updated `main_wasm.go` to delegate directly to `CompilePageWithAssets()`, ensuring browser WASM engine output includes `<script src="assets/js/bundle.js"></script>` and matches native CLI compilation 100%.

---

## [1.1.4] - 2026-07-25

### Added
- **Pure 100% In-Memory Go HTTP Dev Server Engine**: Refactored `pphlx dev` to compile pages and evaluate templates 100% in-memory without creating `.pphlx_dev_cache/` or `.pphlx_router.php` files on disk.
- **2-Pass Dependency Graph Compilation & Component Suppression**: Automatically tracks component dependencies via `@import` statements to inline template components into parent routes while suppressing duplicate component emissions in `dist/`.
- **Safe Empty `dist/` Directory Contents Wipe (`wipeDirContents`)**: Safely clears files and subdirectories inside `dist/*` while preserving the root `dist/` directory handle for active dev servers and file explorers.
- **`.pphlxignore` Git-Style Exclusion Manifest**: Support for `.pphlxignore` build exclusion rules with wildcard matching.
- **High-Performance Go-Optimized Dev Server Request Logger**: Real-time HTTP request logging with channel-buffered non-blocking worker (`logChan`), zero-allocation object pooling (`sync.Pool`), sub-millisecond precision (`µs`/`ms`), and category badges (`(page)`, `(virtual)`, `(asset)`, `(missing)`).
- **Flexible `srcDir` Entry Resolution**: Added support for configuring `srcDir` as either a directory (e.g., `"src"`, `"src/demo"`) or an explicit template file (e.g., `"src/index.pphx"`).
- **In-Memory Static Asset Fallback**: Multi-tier fallback serving static assets from `public/` and `src/` directly in memory without disk copies.
- **Formatted Ready Banner**: Updated CLI dev server startup banner and ANSI color styling.

---

## [1.1.3] - 2026-07-24

### Added
*   **Smart Dev Server HTTP Routing & MIME Polyfill**: Updated `pphlx dev` server handler to route `/` and `/index.php` to serve `text/html; charset=utf-8` directly in browsers (preventing directory listings and file downloads on systems without PHP CLI).
*   **Static Assets Copying**: Automatically walk `public/` directory and copy `public/favicon.svg` and `public/favicon.ico` directly into `outDir` (`dist/`).

---

## [1.1.2] - 2026-07-24

### Added
- **Embedded Binary Scaffolder Engine**: Packed starter template (`src/index.pphx`, `src/layouts/Layout.pphx`, `src/assets/pphlx.svg`, `public/favicon.svg`, `public/favicon.ico`) directly inside native binaries (`pphlx-win.exe`, `pphlx-linux`, `pphlx-macos`) and `pphlx.wasm`. Zero network latency and 100% offline project initialization.
- **Dual Favicon & README Scaffolding**: `pphlx init` automatically writes `public/favicon.ico` (base64 binary), `public/favicon.svg`, and project `README.md` with complete directory tree diagrams.

---

## [1.1.1] - 2026-07-24

### Added
*   **Sub-Millisecond & Pipeline Build Timing**: Added precision build timing output (`✓ Built in 0.8ms`), Standalone Go binary compilation timing (`in 1.18s`), and total pipeline elapsed duration (`in 3.5s`).

### Fixed
*   **Cross-Platform Shell Execution for Vite Delegation**: Replaced hardcoded `cmd /c` with platform check (`runtime.GOOS == "windows"` vs `sh -c`), fixing Vite component bundling failures on Linux, macOS, and WSL environments (`exec: "cmd": executable file not found in $PATH`).
*   **Standalone Go Binary Cross-Platform Build Flags**: Ensured `GOOS` and `GOARCH` environment variable injection works smoothly across non-Windows operating systems during native compilation passes.

---

## [1.1.0] - 2026-07-23

### Added
*   **Clean Root Layout Scaffolding**: Default initialization (`pphlx init`) scaffolds `layouts/Layout.pphx`, `components/`, and `index.pphx` out of `src/` matching monolithic template architectures.

### Fixed
*   **Dev Server Port Allocation & Health Monitoring**: `isPortAvailable` checks IPv4 (`127.0.0.1`), IPv6 (`[::1]`), and wildcard (`0.0.0.0`) sockets. `pphlx dev` actively monitors `php.exe` health for 150ms after launch, automatically incrementing ports (`6321` -> `6322`) on binding collisions to prevent silent dev server failures.
*   **Diagnostic Configuration Errors**: Removed misleading `./test_project/pphlx.config.json` error fallback in favor of clear project configuration diagnostics.
*   **Recursive Watcher Optimization**: Folder watcher now filters `dist/`, `node_modules/`, and system dotfiles to eliminate infinite rebuild loops when `"srcDir": "."`.

---

## [1.0.9] - 2026-07-23

### Added
*   **Multi-Framework Islands Hydration Engine:** Native client hydration mounting support for **React, Preact, SolidJS, Vue 3, and Svelte 4** side-by-side on the same PHP page.
*   **Progressive Hydration:** Selective client hydration triggers (`client:load`, `client:visible`, `client:idle`).
*   **WebAssembly Playground Engine:** Real-time in-browser compilation support via `main_wasm.go` for live template editing at `https://pphlx.org/play`.
*   **Vite Compiler Delegation:** Automatic Vite build integration for compiling `.svelte`, `.vue`, `.jsx`, and `.tsx` islands during build phase.
*   **Brace-Pipe Delimiter Syntax:** `{|= [expression] |}` and `{| [statement] |}` collision-free template expressions.
*   **Asset Bundling:** Automatic extraction of inline `<style>` and `<script>` blocks from components into unified `app.css` and `app.js` output files.
*   **Multi-Target Compiler:** Native targets for `"php"`, `"standalone"` (Go binary server), `"desktop"` (WebView2/WebView), `"android"` (Gradle project scaffold), `"ios"` (Swift Xcode project scaffold), `"ssg"`, `"blade"`, and `"twig"`.
*   **Desktop Native OS Bridge:** Direct native filesystem (`openFileDialog`, `saveFileDialog`), system notification, and window control API (`pphlx.desktop.*`) with custom Go bridge extension support.
*   **SSE Streaming & State Bridge:** Server-Sent Events streaming bridge connecting backend PHP state with frontend client islands.
*   **Recursive Dev Watcher:** File change watcher with debouncing for sub-second template recompilation.
*   **Model Context Protocol (MCP) Server Integration:** Built-in MCP endpoints for documentation search, island generation, and best practice inspection.

---

## [1.0.0] - 2026-01-15

### Added
*   Initial open-source release of PPHLX Compiler Core.
