# Beacon — PPHLX Documentation Template

A fast, lightweight, zero-Node documentation template built on PPHLX's pure-Go **`.md`** and **`.mdhx`** engine.

## Features

- **Pure `.md` guides** — portable, safe Markdown with YAML frontmatter and `:::note` / `:::tip` / `:::caution` / `:::danger` callouts.
- **Extended `.mdhx` pages** — mix Markdown with `@import`, `.pphx` components (`<Steps>`, `<Tabs>`, `<CardGrid>`, `<Since>`, `<ReadMore>`), UI islands, and PHP tags.
- **Auto sidebar, TOC & prev/next** — generated dynamically from `content-manifest.json`.
- **Zero-server instant search** (`Ctrl+K` / `/`) — pure vanilla JS over `content-manifest.json`.
- **Code block titles, line highlights & copy buttons**.
- **Dark / light theme toggle** with `localStorage` persistence.

## Commands

```bash
pphlx dev      # Start local dev server
pphlx build    # Build static site + content-manifest.json + sitemap.xml
pphlx preview  # Preview dist/ locally
pphlx check    # Run AST diagnostics on .pphx, .md, and .mdhx
```

Change `output.target` to `'php'` in `pphlx.config.mjs` to emit dynamic PHP SSR pages from the exact same docs.
