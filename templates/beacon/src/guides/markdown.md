---
title: Markdown Authoring
description: Directives, tables, code blocks, and safety guarantees in .md files.
group: Guides
order: 2
layout: ../layouts/DocsLayout.pphx
---

# Markdown Authoring

Beacon supports standard **`.md`** files with built-in documentation extras compiled directly in Go.

## Callout directives

:::note
Use `:::note` for helpful context and background details.
:::

:::tip[Pro Tip]
Pass a custom title in square brackets like `:::tip[Pro Tip]`.
:::

:::caution
Keep plain `.md` free of server code — PHP tags are automatically escaped.
:::

:::danger
Do not store secrets or tokens inside documentation pages.
:::

## Code blocks with title and highlights

```php title="public/index.php" {2,4}
<?php
$title = "Hello from Beacon";
$mode = "static-or-ssr";
echo htmlspecialchars($title);
```

## Tables

| Feature | `.md` | `.mdhx` |
| :--- | :---: | :---: |
| YAML frontmatter | Yes | Yes |
| `:::directive` callouts | Yes | Yes |
| Headings & auto TOC | Yes | Yes |
| `@import` & `.pphx` components | No | Yes |
| `{|= ... \|}` PHP tags | No | Yes |

> Plain `.md` stays 100% portable and safe for untrusted or CMS-sourced content.
