package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	input := `---
title: "Getting Started"
order: 2
draft: false
tags: [go, php, "zero node"]
authors:
  - alice
  - bob
# comment line
---
# Hello`
	fm, body := parseFrontmatter(input)
	if frontmatterString(fm, "title") != "Getting Started" {
		t.Fatalf("unexpected title: %#v", fm["title"])
	}
	if fm["order"] != 2 {
		t.Fatalf("expected int 2, got %#v", fm["order"])
	}
	if frontmatterBool(fm, "draft", true) != false {
		t.Fatalf("expected draft=false, got %#v", fm["draft"])
	}
	tags, ok := fm["tags"].([]any)
	if !ok || len(tags) != 3 || tags[2] != "zero node" {
		t.Fatalf("unexpected tags: %#v", fm["tags"])
	}
	authors, ok := fm["authors"].([]any)
	if !ok || len(authors) != 2 || authors[1] != "bob" {
		t.Fatalf("unexpected authors: %#v", fm["authors"])
	}
	if strings.TrimSpace(body) != "# Hello" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestPlainMarkdownRenderingAndSafety(t *testing.T) {
	md := `---
title: Safe Doc
description: Pure markdown test
---
# Overview

Welcome to **PPHLX** and ` + "`Map<K, V>`" + ` with *fast* builds and [site](https://pphlx.org).

## Overview

:::tip[Pro Tip]
Use **pure** Markdown for portable docs.
:::

` + "```php title=\"index.php\" {2}\n<?php\necho 'hi';\n```" + `

| Feature | Status |
| :--- | ---: |
| Pure Go | Yes |
| ` + "`{|= ... \\|}`" + ` PHP tags | No |

- [x] Done
- [ ] Todo

Attempted injection: @import Fake from './Fake.pphx'
<FakeComp />
{| echo "NO"; |}
<?php echo "PWN"; ?>
`
	res, err := CompileMarkdownPage(md, ".", ".", false)
	if err != nil {
		t.Fatalf("CompileMarkdownPage (.md) failed: %v", err)
	}
	if res.Format != "md" {
		t.Fatalf("expected format 'md', got %q", res.Format)
	}
	if len(res.Headings) != 2 || res.Headings[0].Slug != "overview" || res.Headings[1].Slug != "overview-1" {
		t.Fatalf("unexpected headings/dedup: %#v", res.Headings)
	}
	checks := []string{
		`<h1 id="overview">Overview</h1>`,
		`<h2 id="overview-1">Overview</h2>`,
		`<strong>PPHLX</strong>`,
		`<code>Map&lt;K, V&gt;</code>`,
		`<aside class="pphlx-aside pphlx-aside-tip" data-directive="tip"><p class="pphlx-aside-title">Pro Tip</p>`,
		`data-title="index.php"`,
		`<span class="line highlight">echo &#39;hi&#39;;</span>`,
		`<th style="text-align:right">Status</th>`,
		`<code>{|= ... |}</code> PHP tags`,
		`<input type="checkbox" disabled checked> Done`,
		`<input type="checkbox" disabled> Todo`,
		`&lt;?php echo "PWN"; ?&gt;`,
	}
	for _, want := range checks {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("expected output to contain %q\nGot:\n%s", want, res.HTML)
		}
	}
	if strings.Contains(res.HTML, "<?php") {
		t.Errorf("plain .md must NEVER contain executable <?php tags, got:\n%s", res.HTML)
	}
	if strings.Contains(res.HTML, "<?=") {
		t.Errorf("plain .md must NEVER contain executable <?= tags, got:\n%s", res.HTML)
	}
}

func TestMdhxComponentsPHPAndLayout(t *testing.T) {
	proj := t.TempDir()
	layoutsDir := filepath.Join(proj, "layouts")
	compsDir := filepath.Join(proj, "components")
	if err := os.MkdirAll(layoutsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(compsDir, 0755); err != nil {
		t.Fatal(err)
	}

	layout := `<!DOCTYPE html>
<html>
<head><title>{{title}}</title>{{PPHLX_CSS}}</head>
<body><main>{{slot}}</main>{{PPHLX_JS}}</body>
</html>`
	_ = os.WriteFile(filepath.Join(layoutsDir, "Docs.pphx"), []byte(layout), 0644)

	badge := `<style>.pphlx-badge { color: #38bdf8; }</style><template><span class="pphlx-badge">{{label}}</span></template>`
	_ = os.WriteFile(filepath.Join(compsDir, "Badge.pphx"), []byte(badge), 0644)

	steps := `<template><div class="pphlx-steps">{{slot}}</div></template>`
	_ = os.WriteFile(filepath.Join(compsDir, "Steps.pphx"), []byte(steps), 0644)

	mdhx := `---
title: Install Guide
layout: ./layouts/Docs.pphx
---
@import Badge from './components/Badge.pphx'
@import Steps from './components/Steps.pphx'

{| $ver = "2.0.0"; |}

# Install <Badge label="v2" />

Current version: {|= $ver |}

<Steps>
1. Download binary
2. Run **pphlx build**
</Steps>

` + "```pphx\n{| echo 'literal example'; |}\n```" + `
`

	res, err := CompileMarkdownPage(mdhx, proj, proj, true)
	if err != nil {
		t.Fatalf("CompileMarkdownPage (.mdhx) failed: %v", err)
	}
	if res.Format != "mdhx" {
		t.Fatalf("expected format 'mdhx', got %q", res.Format)
	}
	if len(res.CSS) == 0 || !strings.Contains(strings.Join(res.CSS, "\n"), ".pphlx-badge") {
		t.Fatalf("expected Badge CSS to be collected, got: %#v", res.CSS)
	}
	checks := []string{
		`<title>Install Guide</title>`,
		`{{PPHLX_CSS}}`,
		`<?php $ver = "2.0.0"; ?>`,
		`<?php echo $ver; ?>`,
		`<span class="pphlx-badge">v2</span>`,
		`<div class="pphlx-steps">`,
		`<li>Download binary</li>`,
		`<strong>pphlx build</strong>`,
		`{| echo &#39;literal example&#39;; |}`,
	}
	for _, want := range checks {
		if !strings.Contains(res.HTML, want) {
			t.Errorf("expected .mdhx output to contain %q\nGot:\n%s", want, res.HTML)
		}
	}
}

func TestMarkdownEndToEndBuildAndManifest(t *testing.T) {
	proj := t.TempDir()
	src := filepath.Join(proj, "src")
	_ = os.MkdirAll(filepath.Join(src, "layouts"), 0755)
	_ = os.MkdirAll(filepath.Join(src, "components"), 0755)
	_ = os.MkdirAll(filepath.Join(src, "guide"), 0755)

	_ = os.WriteFile(filepath.Join(src, "layouts", "Docs.pphx"), []byte(`<!DOCTYPE html><html><head><title>{{title}}</title></head><body>{{slot}}</body></html>`), 0644)
	_ = os.WriteFile(filepath.Join(src, "components", "Since.pphx"), []byte(`<template><span class="since">v{{v}}</span></template>`), 0644)
	_ = os.WriteFile(filepath.Join(src, "index.md"), []byte("---\ntitle: Docs Home\nlayout: ./layouts/Docs.pphx\n---\n# Welcome\n\nFast zero-Node docs.\n"), 0644)
	_ = os.WriteFile(filepath.Join(src, "draft.md"), []byte("---\ntitle: Secret Draft\ndraft: true\n---\n# Draft\n"), 0644)
	_ = os.WriteFile(filepath.Join(src, "guide", "install.mdhx"), []byte("---\ntitle: Install\nlayout: ../layouts/Docs.pphx\n---\n@import Since from '../components/Since.pphx'\n\n# Install\n\n<Since v=\"2.0\" />\n"), 0644)

	activeMode = "build"
	cfg := Config{
		SrcDir:  "src",
		OutDir:  "dist",
		Site:    "https://pphlx.org",
		Base:    "/",
		Sitemap: true,
		Output:  OutputConfig{Target: "ssg"},
	}
	compileAll(cfg, proj)

	// 1. Check emitted pages
	if _, err := os.Stat(filepath.Join(proj, "dist", "index.html")); err != nil {
		t.Fatalf("expected dist/index.html: %v", err)
	}
	installBytes, err := os.ReadFile(filepath.Join(proj, "dist", "guide", "install.html"))
	if err != nil {
		t.Fatalf("expected dist/guide/install.html: %v", err)
	}
	if !strings.Contains(string(installBytes), `<span class="since">v2.0</span>`) {
		t.Fatalf("expected expanded Since component in dist/guide/install.html, got:\n%s", string(installBytes))
	}

	// 2. Layout and imported component must be suppressed from standalone dist output
	if _, err := os.Stat(filepath.Join(proj, "dist", "layouts", "Docs.html")); err == nil {
		t.Errorf("expected frontmatter layout Docs.pphx to be suppressed from dist/")
	}
	if _, err := os.Stat(filepath.Join(proj, "dist", "components", "Since.html")); err == nil {
		t.Errorf("expected imported component Since.pphx to be suppressed from dist/")
	}

	// 3. Sitemap includes index & install, excludes draft
	sitemapBytes, err := os.ReadFile(filepath.Join(proj, "dist", "sitemap.xml"))
	if err != nil {
		t.Fatalf("expected dist/sitemap.xml: %v", err)
	}
	sitemapStr := string(sitemapBytes)
	if !strings.Contains(sitemapStr, "guide/install") {
		t.Errorf("expected sitemap to contain guide/install, got:\n%s", sitemapStr)
	}
	if strings.Contains(sitemapStr, "draft") {
		t.Errorf("expected sitemap to exclude draft:true page, got:\n%s", sitemapStr)
	}

	// 4. content-manifest.json generated with metadata & headings
	manifestBytes, err := os.ReadFile(filepath.Join(proj, "dist", "content-manifest.json"))
	if err != nil {
		t.Fatalf("expected dist/content-manifest.json: %v", err)
	}
	var manifest []MarkdownMeta
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("invalid content-manifest.json: %v", err)
	}
	if len(manifest) != 3 {
		t.Fatalf("expected 3 entries in content-manifest.json, got %d: %s", len(manifest), string(manifestBytes))
	}
}

func TestMarkdownDiagnostics(t *testing.T) {
	proj := t.TempDir()
	src := filepath.Join(proj, "src")
	_ = os.MkdirAll(src, 0755)

	// Plain .md with generic prose `<T>` and `{|` must NOT warn about components or delimiters
	_ = os.WriteFile(filepath.Join(src, "pure.md"), []byte("Use `Map<K, V>` and <Generic> or {| literal\n"), 0644)
	// .mdhx with unimported component outside code fence SHOULD warn; inside code fence must NOT
	_ = os.WriteFile(filepath.Join(src, "ext.mdhx"), []byte("```mdhx\n<Ignored />\n{| open\n```\n\n<MissingComp />\n\n![alt](./nope.png)\n"), 0644)

	diags := RunDiagnostics(src, proj)
	var foundMissingComp, foundMissingImg bool
	for _, d := range diags {
		if d.File == filepath.Join("src", "pure.md") {
			t.Errorf("unexpected diagnostic on pure.md: %s", d.String())
		}
		if strings.Contains(d.Message, "<MissingComp>") {
			foundMissingComp = true
		}
		if strings.Contains(d.Message, "<Ignored>") {
			t.Errorf("should not flag component inside fenced code block: %s", d.String())
		}
		if strings.Contains(d.Message, "./nope.png") {
			foundMissingImg = true
		}
	}
	if !foundMissingComp {
		t.Errorf("expected diagnostic for unimported <MissingComp />, got: %#v", diags)
	}
	if !foundMissingImg {
		t.Errorf("expected diagnostic for missing image ./nope.png, got: %#v", diags)
	}
}
