---
title: Frontmatter Reference
description: All supported YAML frontmatter fields for .md and .mdhx pages.
group: Reference
order: 2
layout: ../layouts/DocsLayout.pphx
---

# Frontmatter Reference

Every `.md` and `.mdhx` file may begin with a YAML frontmatter block delimited by `---`.

```yaml title="src/guides/example.md"
---
title: My Page
description: Short summary for meta tags and search.
layout: ../layouts/DocsLayout.pphx
group: Guides
order: 4
draft: false
sitemap: true
---
```

## Supported fields

| Field | Type | Effect |
| :--- | :--- | :--- |
| `title` | `string` | Page `<title>`, sidebar label, pagination title, and search title. |
| `description` | `string` | `<meta name="description">` and search result snippet. |
| `layout` | `string` | Relative path to a `.pphx` layout wrapping this page. |
| `group` | `string` | Custom sidebar section heading (defaults to folder name). |
| `order` | `number` | Numeric sort order within the sidebar group. |
| `draft` | `boolean` | When `true`, excluded from `sitemap.xml`, sidebar, and search. |
| `sitemap` | `boolean` | Explicitly include or exclude the page from `sitemap.xml`. |
