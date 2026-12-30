---
title: Getting Started
description: Learn how Beacon organizes .md and .mdhx docs pages.
group: Guides
order: 1
layout: ../layouts/DocsLayout.pphx
---

# Getting Started

This page is written in **plain `.md`** — safe, fast, and renders natively on GitHub, VS Code, and Obsidian.

## Project structure

```text title="beacon/"
├── pphlx.config.mjs
├── public/
│   ├── favicon.svg
│   └── assets/
│       ├── beacon.css
│       └── beacon.js
└── src/
    ├── index.mdhx
    ├── guides/
    │   ├── getting-started.md
    │   ├── markdown.md
    │   └── components.mdhx
    ├── reference/
    │   ├── configuration.md
    │   └── frontmatter.md
    ├── components/
    └── layouts/
        └── DocsLayout.pphx
```

## Run locally

```bash
pphlx dev
```

Open the local URL printed by the CLI. Every edit to `.md`, `.mdhx`, or `.pphx` updates live in memory.

## Build for production

```bash
pphlx build
```

PPHLX emits:

- Static HTML pages (or `.php` pages when `target: 'php'`)
- `content-manifest.json` (sidebar groups, headings, excerpts, and search index)
- `sitemap.xml` (automatically excluding `draft: true` pages)

## Checklist

- [x] Pure Go compilation with zero Node runtime
- [x] Dark & light theme toggle
- [x] Mobile-responsive navigation drawer
- [ ] Replace `site` URL in `pphlx.config.mjs` before deploying
