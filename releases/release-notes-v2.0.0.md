## PPHLX Compiler v2.0.0 Release Notes

**Release Date:** 2026-12-23

### Highlights
- **Native Desktop Build Engine (`--target desktop`)**
  - Configurable `output.desktop` block (`title`, `width`, `height`, `appName`, `icon`, `runtime: 'static' | 'php'`), plus `output.goos` / `output.goarch` and `--env` profile overrides.
  - Pure-Go **Windows PE `.rsrc` icon embedding** (`winres.go`) using COFF `.syso` generation with zero external tools (`rc.exe` / `windres`). Embeds `.ico` directly and auto-converts `.png` into multi-size (`16`, `32`, `48`, `256` px) PNG-in-ICO frames (auto-falls back to `public/favicon.ico` / `public/favicon.png` / `dist/favicon.*`).
  - **Per-Monitor DPI Awareness v2** for razor-sharp UI text, SVG icons, title bars, and native Open/Save dialogs on `125%`, `150%`, and `4K` Windows displays.
  - Writable WebView2 `DataPath` under `os.UserCacheDir()/pphlx-desktop/<appName>` for apps installed in read-only directories.
  - Wired `pphlx.desktop.window.minimize()` and `pphlx.desktop.window.maximize()` on Windows.
- **Framework Identity Signature**
  - Injects `<!-- Built with PPHLX v2.0.0 · https://pphlx.org -->` after `<!DOCTYPE html>` and `<meta name="generator" content="PPHLX v2.0.0">` before `</head>` (opt-out with `generator: false`; preserves leading `<?php` blocks).
- **Full `php-cgi` (`net/http/cgi`) Runtime Router**
  - Extracts embedded assets into a temp docroot and routes `/` to `index.html` (or `index.php` fallback) in both `standalone` and `desktop` (`runtime: 'php'`), enabling `$_GET`, `$_POST`, sessions, cookies, redirects, and `include`/`require`.

### Fixes
- `desktop` static mode emits `.html` (zero PHP required on user machines) and compiles Windows GUI executables with `-H=windowsgui -s -w` (no CMD flash).
- Temp-staged `desktop` and `standalone` builds prevent stray files and accidental self-embedding.
- Unix release tarballs now package the binary as `pphlx` to match `install.sh` and Homebrew `Formula/pphlx.rb`.
- Fixed `build-release.ps1` to compile `.` (including `winres.go`), `pphlx.wxs` MSI version to `2.0.0`, installer fallback tags to `v2.0.0`, and template `"pphlx"` deps to `2.0.0`.
- Fixed MCP `protocolVersion` to `"2025-03-26"` and cleaned empty `templates/minimal/components` & `layouts` directories.
- Added verification-only GitHub Actions CI workflow (`.github/workflows/ci.yml`) covering Ubuntu, macOS, and Windows (no releases or publishing).

### SHA256 Checksums
| Artifact | SHA256 |
|---|---|
| `pphlx-darwin-amd64.tar.gz` | `1cb41f8ab1078018e55ed2499d782fc927d000545c7629027c1d745690c63a84` |
| `pphlx-darwin-arm64.tar.gz` | `109a318f4f1d1429cf7149e51c885265c39e199001a09ad9d7c884f015539d61` |
| `pphlx-linux-amd64.tar.gz` | `149dccbbd35775fd6e7d985059dc3b2d9fc279303e0c6b14f50975a240e8d717` |
| `pphlx-linux-arm64.tar.gz` | `835294f0c2433ada1705c25e3c53efbdf7ea0ba98f0d54beb349ddda67079a92` |
| `pphlx-windows-amd64.zip` | `ad47657622b7afe3be87666a1a446af46584dbcfd8a6b488145d015126c1392a` |
| `pphlx.msi` | `7173ce0bcf0dae817cc618db61a356271734dcbcdf0b60086f29cf5527626351` |
