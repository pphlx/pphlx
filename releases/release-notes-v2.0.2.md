## PPHLX Compiler v2.0.2 Release Notes

**Release Date:** 2027-01-02

### Fixed
- **Dev Server `public/index.php` Front-Controller Fallback (`pphlx dev`)**
  - Added a shared `runPhpCgi` helper in `startDevServerAndWatcher` that falls back to `public/index.php` via `php-cgi` when no `.pphx`/`.mdhx`/`.md` page matches a clean URL or root `/` (matching Apache `RewriteRule` / Nginx `try_files $uri /index.php?$query_string`).
  - Standardized `DOCUMENT_ROOT=<project>/public` and `SCRIPT_NAME=/index.php` for both direct `/index.php` requests and clean-URL fallbacks, while preserving `DOCUMENT_ROOT=<projectDir>` for standalone physical `.php` scripts (e.g. `src/api/*.php`).
  - Switched the root-route check from backslash-sensitive `reqPath` to normalized `cleanReq` so `/index.php` and `/index.html` match reliably on Windows.
  - Set `Content-Type: text/plain; charset=utf-8` before `WriteHeader(500)` on `php-cgi` discovery errors so the header is no longer silently dropped.

### Changed
- Bumped compiler version constant, Windows MSI manifest (`pphlx.wxs`), installer fallback tags (`install.ps1`, `install.sh`), and starter template `"pphlx"` dependencies (`beacon`, `minimal`, `spark`) to `2.0.2`.
- Synchronized all multi-platform binaries (`win`, `linux`, `macos`, `wasm`) to `v2.0.2`.

### SHA256 Checksums
| Artifact | SHA256 |
|---|---|
| `pphlx-darwin-amd64.tar.gz` | `dd67bdc27e99c7236da86954e04a7f0c04882bb52d2809a355c23d8320208914` |
| `pphlx-darwin-arm64.tar.gz` | `c70f08b26d76fc3ef6de594bcb848a4a4de815ca3932495db60dd6857e96e16d` |
| `pphlx-linux-amd64.tar.gz` | `4df3410ebcedad7664beae3fb1187406644bd11cea221cff4864af8f37e29b70` |
| `pphlx-linux-arm64.tar.gz` | `4b6e2e708d537b26b90daee40f24b0aadeaee643ca95d3c5227e4c6035b198ab` |
| `pphlx-windows-amd64.zip` | `84ec8af84de17c77000aef28c5ac1bdc634473c98ee4b2fd2a88de2fb9466c6d` |
| `pphlx.msi` | `b893d6e467e7b392f3bc93ee5af1b90604d5be09950af5ecab2462517ae55be2` |
