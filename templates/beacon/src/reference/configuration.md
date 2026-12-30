---
title: Configuration
description: Configure pphlx.config.mjs for static or PHP docs output.
group: Reference
order: 1
layout: ../layouts/DocsLayout.pphx
---

# Configuration

Beacon is configured through a single `pphlx.config.mjs` file at the project root.

```js title="pphlx.config.mjs" {4,7}
export default {
  srcDir: 'src',
  outDir: 'dist',
  site: 'https://example.com',
  base: '/',
  sitemap: true,
  output: {
    target: 'ssg'
  }
};
```

## Options

| Field | Default | Description |
| :--- | :--- | :--- |
| `srcDir` | `'src'` | Root directory containing `.pphx`, `.md`, and `.mdhx` files. |
| `outDir` | `'dist'` | Output directory for compiled pages, assets, and manifests. |
| `site` | `'http://localhost/'` | Canonical URL prefix used inside `sitemap.xml`. |
| `sitemap` | `false` | Emit `sitemap.xml` automatically during builds. |
| `output.target` | `'php'` | Use `'ssg'` for static HTML or `'php'` for dynamic PHP SSR. |
