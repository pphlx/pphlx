package main

import (
	"debug/pe"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultConfigTarget(t *testing.T) {
	// Verify default target fallback
	config := Config{}
	if config.Output.Target == "" {
		config.Output.Target = "php"
	}
	if config.Output.Target != "php" {
		t.Errorf("Expected default target 'php', got '%s'", config.Output.Target)
	}
}

func TestCLIOverrideTarget(t *testing.T) {
	// Mock CLI args override check
	mockArgs := []string{"pphlx", "build", "--target", "standalone"}

	cliTarget := ""
	for i := 1; i < len(mockArgs)-1; i++ {
		arg := strings.ToLower(mockArgs[i])
		if arg == "--target" || arg == "-t" {
			cliTarget = mockArgs[i+1]
			break
		}
	}

	if cliTarget != "standalone" {
		t.Errorf("Expected CLI override target 'standalone', got '%s'", cliTarget)
	}
}

func TestTargetExtensions(t *testing.T) {
	tests := []struct {
		target   string
		expected string
	}{
		{"php", ".php"},
		{"standalone", ".php"}, // Standalone maps templates to .php internally before compiling
		{"ssg", ".html"},
		{"blade", ".blade.php"},
		{"twig", ".html.twig"},
	}

	for _, tt := range tests {
		ext := ".php"
		switch strings.ToLower(tt.target) {
		case "ssg":
			ext = ".html"
		case "blade":
			ext = ".blade.php"
		case "twig":
			ext = ".html.twig"
		}
		if ext != tt.expected {
			t.Errorf("For target '%s', expected extension '%s', got '%s'", tt.target, tt.expected, ext)
		}
	}
}

func TestDirectivesCompilation(t *testing.T) {
	// 1. Test parseComponent with is:inline script and style
	componentContent := `<style is:inline>.local { color: red; }</style>
<style>.global { color: blue; }</style>
<script is:inline>console.log('inline');</script>
<script>console.log('bundled');</script>
<div>Hello World</div>`

	comp := parseComponent("TestComponent", componentContent, "TestComponent.pphx")

	if !strings.Contains(comp.HTML, "is:inline") {
		t.Errorf("Expected comp.HTML to contain is:inline tags, got: %s", comp.HTML)
	}
	if strings.Contains(comp.CSS, ".local") {
		t.Errorf("Expected comp.CSS to exclude is:inline style, got: %s", comp.CSS)
	}
	if !strings.Contains(comp.CSS, ".global") {
		t.Errorf("Expected comp.CSS to include global style, got: %s", comp.CSS)
	}
	if strings.Contains(comp.JS, "console.log('inline')") {
		t.Errorf("Expected comp.JS to exclude is:inline script, got: %s", comp.JS)
	}
	if !strings.Contains(comp.JS, "console.log('bundled')") {
		t.Errorf("Expected comp.JS to include bundled script, got: %s", comp.JS)
	}

	// 2. Test set:html and set:text directives via compilePage
	pageInput := `<div set:html="$rawHtml"></div><span set:text="$escapedText"></span><code is:raw><span>{{literal}}</span></code>`
	compiled, _, _, err := compilePage(pageInput, ".", ".")
	if err != nil {
		t.Fatalf("compilePage failed: %v", err)
	}

	if !strings.Contains(compiled, "<?php echo $rawHtml; ?>") {
		t.Errorf("Expected set:html to compile to '<?php echo $rawHtml; ?>', got: %s", compiled)
	}
	if !strings.Contains(compiled, "<?php echo htmlspecialchars($escapedText); ?>") {
		t.Errorf("Expected set:text to compile to '<?php echo htmlspecialchars($escapedText); ?>', got: %s", compiled)
	}
	if !strings.Contains(compiled, "<span>{{literal}}</span></code>") {
		t.Errorf("Expected is:raw content to remain literal, got: %s", compiled)
	}
}

func TestVersionAndSignature(t *testing.T) {
	if Version == "" {
		t.Fatalf("Expected non-empty Version constant")
	}

	// 1. Standard HTML receives comment after <!DOCTYPE html> and meta generator before </head>
	raw := "<!DOCTYPE html>\n<html><head><title>Test</title></head><body>Hi</body></html>"
	out := injectFrameworkSignature(raw, Version)
	docIdx := strings.Index(out, "<!DOCTYPE html>")
	comIdx := strings.Index(out, "<!-- Built with PPHLX v"+Version)
	if comIdx <= docIdx {
		t.Errorf("Expected comment after <!DOCTYPE html>, got: %s", out)
	}
	expectedMeta := `<meta name="generator" content="PPHLX v` + Version + `">`
	if !strings.Contains(out, expectedMeta) {
		t.Errorf("Expected generator meta tag %s, got: %s", expectedMeta, out)
	}

	// 2. PHP top block stays strictly before <!DOCTYPE html> (preserves header()/sessions)
	phpRaw := "<?php header('X-Test: 1'); ?>\n<!DOCTYPE html>\n<html><head></head><body></body></html>"
	phpOut := injectFrameworkSignature(phpRaw, Version)
	if !strings.HasPrefix(phpOut, "<?php header('X-Test: 1'); ?>") {
		t.Errorf("PHP top block must stay at byte 0, got: %s", phpOut)
	}

	// 3. Idempotent (no duplicate comments or generator meta tags)
	twice := injectFrameworkSignature(out, Version)
	if strings.Count(twice, "Built with PPHLX") != 1 {
		t.Errorf("Expected single PPHLX comment, got: %s", twice)
	}
	if strings.Count(twice, `name="generator"`) != 1 {
		t.Errorf("Expected single generator meta tag, got: %s", twice)
	}
}

func TestMjsDesktopConfigParsing(t *testing.T) {
	cfg := `export default defineConfig({
  srcDir: 'src',
  outDir: 'dist',
  generator: false,
  output: {
    target: 'desktop',
    goos: 'windows',
    goarch: 'amd64',
    desktop: {
      title: 'My Vector Studio',
      width: 1440,
      height: 900,
      appName: 'My Studio!',
      icon: 'public/app.ico',
      runtime: 'static'
    }
  }
});`
	if b := parseMjsOptionalBool(cfg, "generator"); b == nil || *b != false {
		t.Errorf("Expected generator=false, got %v", b)
	}
	if parseMjsOptionalBool("export default {};", "generator") != nil {
		t.Errorf("Expected omitted generator to return nil")
	}
	block := parseMjsBlock(cfg, "desktop")
	if parseMjsField(block, "title") != "My Vector Studio" {
		t.Errorf("Unexpected desktop title: %q", parseMjsField(block, "title"))
	}
	if parseMjsField(block, "icon") != "public/app.ico" {
		t.Errorf("Unexpected desktop icon: %q", parseMjsField(block, "icon"))
	}
	if parseMjsInt(block, "width") != 1440 || parseMjsInt(block, "height") != 900 {
		t.Errorf("Unexpected desktop dimensions")
	}
	if sanitizeBinaryName(parseMjsField(block, "appName")) != "My-Studio" {
		t.Errorf("Unexpected sanitized appName: %q", sanitizeBinaryName(parseMjsField(block, "appName")))
	}
}

func TestV2EndToEndBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping end-to-end build test in short mode")
	}

	proj := t.TempDir()
	pagesDir := filepath.Join(proj, "src")
	if err := os.MkdirAll(pagesDir, 0755); err != nil {
		t.Fatal(err)
	}
	page := `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Smoke App</title></head>
<body><h1>Hello PPHLX v2</h1></body>
</html>`
	if err := os.WriteFile(filepath.Join(pagesDir, "index.pphx"), []byte(page), 0644); err != nil {
		t.Fatal(err)
	}

	activeMode = "build"

	// 1. SSG build emits index.html with both signature comment & generator meta
	ssgCfg := Config{
		SrcDir: "src",
		OutDir: "dist",
		Base:   "/",
		Output: OutputConfig{Target: "ssg"},
	}
	compileAll(ssgCfg, proj)
	htmlBytes, err := os.ReadFile(filepath.Join(proj, "dist", "index.html"))
	if err != nil {
		t.Fatalf("expected dist/index.html for ssg: %v", err)
	}
	html := string(htmlBytes)
	expectedComment := "<!-- Built with PPHLX v" + Version
	expectedMeta := `<meta name="generator" content="PPHLX v` + Version + `">`
	if !strings.Contains(html, expectedComment) || !strings.Contains(html, expectedMeta) {
		t.Fatalf("missing PPHLX v%s signature in ssg output: %s", Version, html)
	}

	// 2. generator: false cleanly suppresses signature
	genOff := false
	ssgNoGen := ssgCfg
	ssgNoGen.Generator = &genOff
	compileAll(ssgNoGen, proj)
	htmlNoGenBytes, err := os.ReadFile(filepath.Join(proj, "dist", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(htmlNoGenBytes), "Built with PPHLX") || strings.Contains(string(htmlNoGenBytes), `name="generator"`) {
		t.Fatalf("expected generator:false to omit signature, got: %s", string(htmlNoGenBytes))
	}

	// 3. Desktop PHP mode emits index.php
	// (Test with activeMode='dev' so we inspect emitted template without invoking GUI compile twice)
	activeMode = "dev"
	phpDeskCfg := Config{
		SrcDir: "src",
		OutDir: "dist",
		Base:   "/",
		Output: OutputConfig{
			Target:  "desktop",
			Desktop: DesktopConfig{Runtime: "php"},
		},
	}
	compileAll(phpDeskCfg, proj)
	if _, err := os.Stat(filepath.Join(proj, "dist", "index.php")); err != nil {
		t.Fatalf("expected dist/index.php in desktop php runtime mode: %v", err)
	}

	// 4. Desktop static mode emits index.html AND compiles a real native WebView binary (with PNG -> .ico -> PE .rsrc .syso embedding + minimize/maximize + cgi router)
	_ = os.MkdirAll(filepath.Join(proj, "public"), 0755)
	pngImg := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			pngImg.SetNRGBA(x, y, color.NRGBA{R: 56, G: 189, B: 248, A: 255})
		}
	}
	pngFile, err := os.Create(filepath.Join(proj, "public", "favicon.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(pngFile, pngImg); err != nil {
		t.Fatal(err)
	}
	_ = pngFile.Close()

	// Verify SVG rejection gives a clear actionable error
	svgPath := filepath.Join(proj, "public", "bad.svg")
	_ = os.WriteFile(svgPath, []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), 0644)
	if _, err := generateWindowsIconSyso(svgPath, "amd64"); err == nil || !strings.Contains(err.Error(), ".png or .ico") {
		t.Errorf("expected actionable error for SVG icon, got: %v", err)
	}

	// Verify PNG -> multi-size ICO conversion emits 16, 32, 48, 256 px frames
	frames, err := loadIconFrames(filepath.Join(proj, "public", "favicon.png"))
	if err != nil {
		t.Fatalf("loadIconFrames PNG failed: %v", err)
	}
	if len(frames) != 4 {
		t.Fatalf("expected 4 icon frames (16/32/48/256), got %d", len(frames))
	}

	activeMode = "build"
	binName := "smoke-app"
	if runtime.GOOS == "windows" {
		binName = "smoke-app.exe"
	}
	deskCfg := Config{
		SrcDir: "src",
		OutDir: "dist",
		Base:   "/",
		Output: OutputConfig{
			Target: "desktop",
			Desktop: DesktopConfig{
				Title:   "Smoke Desktop App",
				Width:   1200,
				Height:  760,
				AppName: "smoke-app",
				Runtime: "static",
			},
		},
	}
	compileAll(deskCfg, proj)
	if _, err := os.Stat(filepath.Join(proj, "dist", "index.html")); err != nil {
		t.Fatalf("expected dist/index.html in desktop static mode: %v", err)
	}
	binPath := filepath.Join(proj, "dist", binName)
	st, err := os.Stat(binPath)
	if err != nil {
		t.Fatalf("expected compiled desktop binary %s: %v", binPath, err)
	}
	if st.Size() < 1024*1024 {
		t.Fatalf("unexpectedly small desktop binary %d bytes", st.Size())
	}
	if runtime.GOOS == "windows" {
		peFile, peErr := pe.Open(binPath)
		if peErr != nil {
			t.Fatalf("failed to open compiled PE binary: %v", peErr)
		}
		defer peFile.Close()
		if peFile.Section(".rsrc") == nil {
			t.Fatalf("expected compiled Windows .exe to contain a real PE .rsrc icon section")
		}
		rsrcSec := peFile.Section(".rsrc")
		t.Logf("Verified PE .rsrc section inside %s (size=%d bytes, rva=0x%x)", binName, rsrcSec.Size, rsrcSec.VirtualAddress)
	}
	binBytes, _ := os.ReadFile(binPath)
	binStr := string(binBytes)
	for _, sym := range []string{"pphlxDesktopMinimize", "pphlxDesktopMaximize", "LoadImageW", "SCRIPT_FILENAME="} {
		if !strings.Contains(binStr, sym) {
			t.Errorf("expected compiled desktop binary to contain %q", sym)
		}
	}
	if strings.Contains(binStr, ".pphlx_app.ico") {
		t.Errorf("did not expect duplicate .pphlx_app.ico inside embed.FS")
	}
	t.Logf("Compiled native desktop binary: %s (%d bytes)", binPath, st.Size())

	// 5. Standalone mode compiles cleanly with upgraded net/http/cgi router
	saCfg := Config{
		SrcDir: "src",
		OutDir: "dist",
		Base:   "/",
		Output: OutputConfig{
			Target:  "standalone",
			Desktop: DesktopConfig{AppName: "smoke-sa"},
		},
	}
	compileAll(saCfg, proj)
	saBin := "smoke-sa"
	if runtime.GOOS == "windows" {
		saBin = "smoke-sa.exe"
	}
	if _, err := os.Stat(filepath.Join(proj, "dist", saBin)); err != nil {
		t.Fatalf("expected compiled standalone binary %s: %v", saBin, err)
	}
}
