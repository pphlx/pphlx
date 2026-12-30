package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// MarkdownHeading represents an extracted heading for automatic TOC generation.
type MarkdownHeading struct {
	Depth int    `json:"depth"`
	Slug  string `json:"slug"`
	Text  string `json:"text"`
}

// MarkdownMeta captures compile-time metadata for a .md or .mdhx page.
type MarkdownMeta struct {
	Slug        string            `json:"slug"`
	URL         string            `json:"url"`
	Source      string            `json:"source"`
	Format      string            `json:"format"` // "md" | "mdhx"
	Title       string            `json:"title,omitempty"`
	Description string            `json:"description,omitempty"`
	Frontmatter map[string]any    `json:"frontmatter,omitempty"`
	Headings    []MarkdownHeading `json:"headings,omitempty"`
	Excerpt     string            `json:"excerpt,omitempty"`
}

// MarkdownResult holds the compiled output and extracted metadata from a .md / .mdhx file.
type MarkdownResult struct {
	HTML        string
	CSS         []string
	JS          []string
	Frontmatter map[string]any
	Headings    []MarkdownHeading
	Excerpt     string
	Format      string
}

var (
	mdFenceOpenRegex     = regexp.MustCompile(`^(\x60{3,}|~{3,})\s*(.*)$`)
	mdDirectiveOpenRegex = regexp.MustCompile(`^(:{3,})([a-zA-Z][a-zA-Z0-9_-]*)(?:\[([^\]]*)\])?\s*$`)
	mdDirectiveCloseRe   = regexp.MustCompile(`^(:{3,})\s*$`)
	mdATXHeadingRegex    = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	mdHruleRegex         = regexp.MustCompile(`^\s*(?:(\*\s*){3,}|(-\s*){3,}|(_\s*){3,})$`)
	mdULRegex            = regexp.MustCompile(`^(\s*)([-*+])\s+(.*)$`)
	mdOLRegex            = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	mdTaskRegex          = regexp.MustCompile(`^\[([ xX])\]\s+(.*)$`)
	mdTableSepCellRegex  = regexp.MustCompile(`^:?-{3,}:?$`)
	mdCodeTitleRegex     = regexp.MustCompile(`title=(?:"([^"]*)"|'([^']*)'|([^\s}]+))`)
	mdCodeHighlightRegex = regexp.MustCompile(`\{([0-9,\s-]+)\}`)
	mdCompTagOpenRegex   = regexp.MustCompile(`^<([A-Z][A-Za-z0-9_]*)\b((?:[^>"']|"[^"]*"|'[^']*')*)>\s*$`)
	mdCompSelfCloseRegex = regexp.MustCompile(`^<([A-Z][A-Za-z0-9_]*)\b((?:[^>"']|"[^"]*"|'[^']*')*)/>\s*$`)
	mdInlineCodeRegex    = regexp.MustCompile("(`+)([^`]+?)`+")
	mdImageRegex         = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+"([^"]*)")?\)`)
	mdLinkRegex          = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)(?:\s+"([^"]*)")?\)`)
	mdAutolinkRegex      = regexp.MustCompile(`<(https?://[^>\s]+)>`)
	mdBoldAsteriskRegex  = regexp.MustCompile(`\*\*([^*]+?)\*\*`)
	mdBoldUnderscoreRe   = regexp.MustCompile(`__([^_]+?)__`)
	mdItalicAsteriskRe   = regexp.MustCompile(`\*([^*\n]+?)\*`)
	mdItalicUnderscoreRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])_([^_\n]+?)_(?:$|[^A-Za-z0-9_])`)
	mdStrikeRegex        = regexp.MustCompile(`~~([^~]+?)~~`)
	mdStripHTMLRegex     = regexp.MustCompile(`<[^>]+>`)
)

func isMdhxFile(filePath string) bool {
	return strings.HasSuffix(strings.ToLower(filePath), ".mdhx")
}

func isPlainMarkdownFile(filePath string) bool {
	return strings.HasSuffix(strings.ToLower(filePath), ".md")
}

func isMarkdownFile(filePath string) bool {
	return isPlainMarkdownFile(filePath) || isMdhxFile(filePath)
}

func trimTemplateExt(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".pphx"):
		return name[:len(name)-len(".pphx")]
	case strings.HasSuffix(lower, ".mdhx"):
		return name[:len(name)-len(".mdhx")]
	case strings.HasSuffix(lower, ".md"):
		return name[:len(name)-len(".md")]
	default:
		return name
	}
}

// parseFrontmatter extracts a leading YAML frontmatter block delimited by --- lines.
// Supports scalars (string, bool, int, float), inline arrays, and simple block lists.
func parseFrontmatter(src string) (map[string]any, string) {
	cleaned := strings.TrimPrefix(src, "\ufeff")
	normalized := strings.ReplaceAll(cleaned, "\r\n", "\n")

	if !strings.HasPrefix(normalized, "---\n") {
		return map[string]any{}, normalized
	}

	rest := normalized[4:]
	endIdx := strings.Index(rest, "\n---\n")
	endLen := 5
	if endIdx == -1 {
		if strings.HasSuffix(rest, "\n---") {
			endIdx = len(rest) - 4
			endLen = 4
		} else {
			return map[string]any{}, normalized
		}
	}

	yamlBlock := rest[:endIdx]
	body := rest[endIdx+endLen:]

	fm := make(map[string]any)
	lines := strings.Split(yamlBlock, "\n")
	currentListKey := ""

	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// List item under previous key
		if currentListKey != "" && strings.HasPrefix(trimmed, "- ") {
			item := parseYAMLScalar(strings.TrimSpace(trimmed[2:]))
			if existing, ok := fm[currentListKey].([]any); ok {
				fm[currentListKey] = append(existing, item)
			} else {
				fm[currentListKey] = []any{item}
			}
			continue
		}

		colonIdx := strings.IndexByte(trimmed, ':')
		if colonIdx <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:colonIdx])
		valRaw := strings.TrimSpace(trimmed[colonIdx+1:])
		currentListKey = ""

		if valRaw == "" {
			// Prepare for possible block list items on following lines
			fm[key] = []any{}
			currentListKey = key
			continue
		}

		if strings.HasPrefix(valRaw, "[") && strings.HasSuffix(valRaw, "]") {
			inner := strings.TrimSpace(valRaw[1 : len(valRaw)-1])
			var items []any
			if inner != "" {
				for _, part := range splitYAMLInlineList(inner) {
					items = append(items, parseYAMLScalar(strings.TrimSpace(part)))
				}
			}
			fm[key] = items
			continue
		}

		fm[key] = parseYAMLScalar(valRaw)
	}

	return fm, body
}

func splitYAMLInlineList(inner string) []string {
	var parts []string
	var buf strings.Builder
	var quote byte
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if quote != 0 {
			buf.WriteByte(c)
			if c == quote && (i == 0 || inner[i-1] != '\\') {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			buf.WriteByte(c)
			continue
		}
		if c == ',' {
			parts = append(parts, buf.String())
			buf.Reset()
			continue
		}
		buf.WriteByte(c)
	}
	if buf.Len() > 0 {
		parts = append(parts, buf.String())
	}
	return parts
}

func parseYAMLScalar(raw string) any {
	if len(raw) >= 2 && ((raw[0] == '"' && raw[len(raw)-1] == '"') || (raw[0] == '\'' && raw[len(raw)-1] == '\'')) {
		unquoted := raw[1 : len(raw)-1]
		if raw[0] == '"' {
			unquoted = strings.ReplaceAll(unquoted, `\"`, `"`)
			unquoted = strings.ReplaceAll(unquoted, `\\`, `\`)
		}
		return unquoted
	}
	// Strip inline comment for unquoted scalars
	if hashIdx := strings.Index(raw, " #"); hashIdx >= 0 {
		raw = strings.TrimSpace(raw[:hashIdx])
	}
	lower := strings.ToLower(raw)
	if lower == "true" {
		return true
	}
	if lower == "false" {
		return false
	}
	if lower == "null" || lower == "~" {
		return nil
	}
	if iv, err := strconv.Atoi(raw); err == nil {
		return iv
	}
	if fv, err := strconv.ParseFloat(raw, 64); err == nil {
		return fv
	}
	return raw
}

func frontmatterString(fm map[string]any, key string) string {
	v, ok := fm[key]
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func frontmatterBool(fm map[string]any, key string, fallback bool) bool {
	v, ok := fm[key]
	if !ok || v == nil {
		return fallback
	}
	if b, ok := v.(bool); ok {
		return b
	}
	lower := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", v)))
	if lower == "true" {
		return true
	}
	if lower == "false" {
		return false
	}
	return fallback
}

func slugifyHeading(text string, seen map[string]int) string {
	plain := strings.TrimSpace(mdStripHTMLRegex.ReplaceAllString(text, ""))
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(plain) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "section"
	}
	if count, exists := seen[slug]; exists {
		seen[slug] = count + 1
		return fmt.Sprintf("%s-%d", slug, count)
	}
	seen[slug] = 1
	return slug
}

type mdParser struct {
	allowMdhx  bool
	headings   []MarkdownHeading
	seenSlugs  map[string]int
	excerpt    string
	codeBlocks map[string]string
	codeCount  int
}

func (p *mdParser) stashCode(htmlStr string) string {
	if !p.allowMdhx {
		return htmlStr
	}
	key := fmt.Sprintf("___PPHLX_MD_CODE_%d___", p.codeCount)
	p.codeCount++
	p.codeBlocks[key] = htmlStr
	return key
}

func (p *mdParser) unstashCode(s string) string {
	if len(p.codeBlocks) == 0 {
		return s
	}
	out := s
	for k, v := range p.codeBlocks {
		out = strings.ReplaceAll(out, k, v)
	}
	return out
}

// CompileMarkdownPage compiles a pure .md or extended .mdhx file into HTML/PHP, assets, and metadata.
// - .md: pure Markdown + YAML frontmatter + safe :::directive callouts. ZERO @import, ZERO components, ZERO PHP execution.
// - .mdhx: Markdown + YAML frontmatter + :::directives + @import + .pphx/island components + {| |}/{|= |} PHP tags.
func CompileMarkdownPage(content string, currentDir string, srcDir string, isMdhx bool) (*MarkdownResult, error) {
	format := "md"
	if isMdhx {
		format = "mdhx"
	}

	fm, body := parseFrontmatter(content)

	var imports []string
	protectedBlocks := make(map[string]string)
	protectCount := 0
	protect := func(val string) string {
		key := fmt.Sprintf("___PPHLX_MD_PROTECT_%d___", protectCount)
		protectCount++
		protectedBlocks[key] = val
		return key
	}

	if isMdhx {
		// 1. Extract @import lines outside fenced code blocks
		bodyLines := strings.Split(body, "\n")
		var keptLines []string
		inFence := false
		fenceMarker := ""
		for _, line := range bodyLines {
			if fmMatch := mdFenceOpenRegex.FindStringSubmatch(line); fmMatch != nil {
				marker := fmMatch[1]
				if !inFence {
					inFence = true
					fenceMarker = marker
				} else if strings.HasPrefix(strings.TrimSpace(line), fenceMarker) && strings.TrimSpace(fmMatch[2]) == "" {
					inFence = false
					fenceMarker = ""
				}
				keptLines = append(keptLines, line)
				continue
			}
			if !inFence && strings.HasPrefix(strings.TrimSpace(line), "@import ") {
				imports = append(imports, strings.TrimSpace(line))
				continue
			}
			keptLines = append(keptLines, line)
		}
		body = strings.Join(keptLines, "\n")

		// 2. Protect <style>, <script>, and brace-pipe PHP blocks outside fenced/inline code
		body = protectMdhxSpans(body, protect)
	}

	p := &mdParser{
		allowMdhx:  isMdhx,
		seenSlugs:  make(map[string]int),
		codeBlocks: make(map[string]string),
	}

	renderedBody := p.renderBlocks(strings.Split(body, "\n"))

	var cssBundles []string
	var jsBundles []string

	if isMdhx {
		// Restore protected PHP / style / script spans before handing to compilePage
		for k, v := range protectedBlocks {
			renderedBody = strings.ReplaceAll(renderedBody, k, v)
		}

		// Prepend @import statements and compile components, islands, and brace-pipe PHP via compilePage
		var pageBuf strings.Builder
		for _, imp := range imports {
			pageBuf.WriteString(imp)
			pageBuf.WriteByte('\n')
		}
		pageBuf.WriteString(renderedBody)

		compiled, css, js, err := compilePage(pageBuf.String(), currentDir, srcDir)
		if err != nil {
			return nil, err
		}
		// Restore rendered code blocks / inline code spans AFTER compilePage so
		// example {| ... |} and <Component /> syntax inside code is never executed.
		for k, v := range p.codeBlocks {
			compiled = strings.ReplaceAll(compiled, k, v)
		}
		renderedBody = compiled
		cssBundles = append(cssBundles, css...)
		jsBundles = append(jsBundles, js...)
	} else {
		// Strict safety guarantee: plain .md can NEVER execute PHP tags.
		renderedBody = strings.ReplaceAll(renderedBody, "<?", "&lt;?")
		renderedBody = strings.ReplaceAll(renderedBody, "?>", "?&gt;")
	}

	// Optional frontmatter layout wrapping (shared by both .md and .mdhx).
	// Layout is compiled FIRST using a sentinel slot so plain .md content is never re-parsed as template code.
	layoutRef := strings.TrimSpace(frontmatterString(fm, "layout"))
	if layoutRef != "" {
		layoutPath := resolveLayoutPath(layoutRef, currentDir, srcDir)
		if layoutPath == "" {
			return nil, fmt.Errorf("frontmatter layout not found: %s", layoutRef)
		}
		layoutBytes, err := readProjectFile(layoutPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read frontmatter layout %s: %w", layoutRef, err)
		}

		const slotSentinel = "___PPHLX_MD_LAYOUT_SLOT___"
		layoutCompiled, lCSS, lJS, err := compilePage(string(layoutBytes), filepath.Dir(layoutPath), srcDir)
		if err != nil {
			return nil, fmt.Errorf("failed to compile frontmatter layout %s: %w", layoutRef, err)
		}
		cssBundles = append(cssBundles, lCSS...)
		jsBundles = append(jsBundles, lJS...)

		// Replace layout slot placeholder with sentinel first so frontmatter interpolation can't touch body prose
		layoutCompiled = strings.ReplaceAll(layoutCompiled, "{{slot}}", slotSentinel)
		layoutCompiled = strings.ReplaceAll(layoutCompiled, "{|= $slot; |}", slotSentinel)
		layoutCompiled = strings.ReplaceAll(layoutCompiled, "{|= $slot |}", slotSentinel)
		layoutCompiled = strings.ReplaceAll(layoutCompiled, "<?php echo $slot; ?>", slotSentinel)

		// Interpolate frontmatter placeholders in the layout (preserving {{PPHLX_CSS}} & {{PPHLX_JS}})
		layoutCompiled = interpolateFrontmatterVars(layoutCompiled, fm)

		// Finally inject the rendered Markdown body verbatim (never re-parsed)
		if strings.Contains(layoutCompiled, slotSentinel) {
			renderedBody = strings.ReplaceAll(layoutCompiled, slotSentinel, renderedBody)
		} else {
			renderedBody = layoutCompiled + "\n" + renderedBody
		}
	}

	return &MarkdownResult{
		HTML:        renderedBody,
		CSS:         cssBundles,
		JS:          jsBundles,
		Frontmatter: fm,
		Headings:    p.headings,
		Excerpt:     p.excerpt,
		Format:      format,
	}, nil
}

func resolveLayoutPath(layoutRef string, currentDir string, srcDir string) string {
	candidates := []string{
		filepath.Clean(filepath.Join(currentDir, layoutRef)),
		filepath.Clean(filepath.Join(srcDir, layoutRef)),
	}
	for _, c := range candidates {
		if projectFileExists(c) {
			return c
		}
		if filepath.Ext(c) == "" && projectFileExists(c+".pphx") {
			return c + ".pphx"
		}
	}
	return ""
}

func interpolateFrontmatterVars(layout string, fm map[string]any) string {
	return phpShortTagRegex.ReplaceAllStringFunc(layout, func(match string) string {
		sub := phpShortTagRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		key := sub[1]
		if key == "PPHLX_CSS" || key == "PPHLX_JS" {
			return match
		}
		defVal := ""
		if len(sub) > 2 {
			defVal = sub[2]
		}
		if v, exists := fm[key]; exists && v != nil {
			return fmt.Sprintf("%v", v)
		}
		return defVal
	})
}

// protectMdhxSpans replaces <style>, <script>, and brace-pipe {| ... |} blocks outside fenced/inline code.
func protectMdhxSpans(body string, protect func(string) string) string {
	lines := strings.Split(body, "\n")
	var out []string
	inFence := false
	fenceMarker := ""
	var rawBlock strings.Builder
	rawEndTag := ""

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if rawEndTag != "" {
			rawBlock.WriteString(line)
			if strings.Contains(strings.ToLower(line), rawEndTag) {
				out = append(out, protect(rawBlock.String()))
				rawBlock.Reset()
				rawEndTag = ""
			} else {
				rawBlock.WriteByte('\n')
			}
			continue
		}

		if fmMatch := mdFenceOpenRegex.FindStringSubmatch(line); fmMatch != nil {
			marker := fmMatch[1]
			if !inFence {
				inFence = true
				fenceMarker = marker
			} else if strings.HasPrefix(strings.TrimSpace(line), fenceMarker) && strings.TrimSpace(fmMatch[2]) == "" {
				inFence = false
				fenceMarker = ""
			}
			out = append(out, line)
			continue
		}

		if inFence {
			out = append(out, line)
			continue
		}

		trimmedLower := strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(trimmedLower, "<style") {
			if strings.Contains(trimmedLower, "</style>") {
				out = append(out, protect(line))
			} else {
				rawBlock.WriteString(line + "\n")
				rawEndTag = "</style>"
			}
			continue
		}
		if strings.HasPrefix(trimmedLower, "<script") {
			if strings.Contains(trimmedLower, "</script>") {
				out = append(out, protect(line))
			} else {
				rawBlock.WriteString(line + "\n")
				rawEndTag = "</script>"
			}
			continue
		}

		// Protect multi-line or single-line {| ... |} blocks outside inline backticks
		if strings.Contains(line, "{|") {
			chunk := line
			for strings.Count(chunk, "{|") > strings.Count(chunk, "|}") && i+1 < len(lines) {
				i++
				chunk += "\n" + lines[i]
			}
			out = append(out, protectBracePipeOutsideInlineCode(chunk, protect))
			continue
		}

		out = append(out, line)
	}
	if rawBlock.Len() > 0 {
		out = append(out, protect(rawBlock.String()))
	}
	return strings.Join(out, "\n")
}

func protectBracePipeOutsideInlineCode(s string, protect func(string) string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '`' {
			end := strings.IndexByte(s[i+1:], '`')
			if end >= 0 {
				out.WriteString(s[i : i+1+end+1])
				i += end + 2
				continue
			}
		}
		if i+1 < len(s) && s[i] == '{' && s[i+1] == '|' {
			end := strings.Index(s[i+2:], "|}")
			if end >= 0 {
				out.WriteString(protect(s[i : i+2+end+2]))
				i += end + 4
				continue
			}
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func (p *mdParser) renderBlocks(lines []string) string {
	var out strings.Builder
	i := 0
	n := len(lines)

	for i < n {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			i++
			continue
		}

		// 1. Fenced code block (``` or ~~~)
		if fm := mdFenceOpenRegex.FindStringSubmatch(line); fm != nil {
			fence := fm[1]
			info := strings.TrimSpace(fm[2])
			var codeLines []string
			i++
			for i < n {
				curTrim := strings.TrimSpace(lines[i])
				if strings.HasPrefix(curTrim, fence) && strings.TrimSpace(strings.TrimPrefix(curTrim, fence)) == "" {
					i++
					break
				}
				codeLines = append(codeLines, lines[i])
				i++
			}
			out.WriteString(p.stashCode(renderCodeFence(info, codeLines)))
			out.WriteByte('\n')
			continue
		}

		// 2. Container directive (:::note, :::tip, :::caution, :::danger, etc.)
		if dm := mdDirectiveOpenRegex.FindStringSubmatch(trimmed); dm != nil {
			fenceLen := len(dm[1])
			kind := strings.ToLower(dm[2])
			title := strings.TrimSpace(dm[3])
			if title == "" {
				title = defaultDirectiveTitle(kind)
			}
			depth := 1
			var inner []string
			i++
			for i < n && depth > 0 {
				innerTrim := strings.TrimSpace(lines[i])
				if openInner := mdDirectiveOpenRegex.FindStringSubmatch(innerTrim); openInner != nil {
					depth++
					inner = append(inner, lines[i])
				} else if closeInner := mdDirectiveCloseRe.FindStringSubmatch(innerTrim); closeInner != nil && len(closeInner[1]) >= fenceLen && depth == 1 {
					depth = 0
					i++
					break
				} else if mdDirectiveCloseRe.MatchString(innerTrim) && depth > 1 {
					depth--
					inner = append(inner, lines[i])
				} else {
					inner = append(inner, lines[i])
				}
				i++
			}
			innerHTML := p.renderBlocks(inner)
			out.WriteString(fmt.Sprintf(
				`<aside class="pphlx-aside pphlx-aside-%s" data-directive="%s"><p class="pphlx-aside-title">%s</p><div class="pphlx-aside-body">%s</div></aside>`+"\n",
				html.EscapeString(kind),
				html.EscapeString(kind),
				html.EscapeString(title),
				innerHTML,
			))
			continue
		}

		// 3. .mdhx protected placeholder line (PHP block / <style> / <script>)
		if p.allowMdhx && strings.HasPrefix(trimmed, "___PPHLX_MD_PROTECT_") && strings.HasSuffix(trimmed, "___") {
			out.WriteString(trimmed)
			out.WriteByte('\n')
			i++
			continue
		}

		// 4. .mdhx PascalCase component self-closing or block tag
		if p.allowMdhx {
			if sc := mdCompSelfCloseRegex.FindStringSubmatch(trimmed); sc != nil {
				out.WriteString(trimmed)
				out.WriteByte('\n')
				i++
				continue
			}
			if op := mdCompTagOpenRegex.FindStringSubmatch(trimmed); op != nil {
				tagName := op[1]
				attrs := op[2]
				closeTag := "</" + tagName + ">"
				if strings.HasSuffix(trimmed, closeTag) {
					out.WriteString(trimmed)
					out.WriteByte('\n')
					i++
					continue
				}
				depth := 1
				var inner []string
				i++
				for i < n && depth > 0 {
					curTrim := strings.TrimSpace(lines[i])
					if curOpen := mdCompTagOpenRegex.FindStringSubmatch(curTrim); curOpen != nil && curOpen[1] == tagName && !strings.HasSuffix(curTrim, closeTag) {
						depth++
						inner = append(inner, lines[i])
					} else if curTrim == closeTag {
						depth--
						if depth > 0 {
							inner = append(inner, lines[i])
						}
					} else {
						inner = append(inner, lines[i])
					}
					i++
				}
				innerHTML := p.renderBlocks(inner)
				out.WriteString(fmt.Sprintf("<%s%s>\n%s</%s>\n", tagName, attrs, innerHTML, tagName))
				continue
			}
		}

		// 5. ATX Heading (# .. ######)
		if hm := mdATXHeadingRegex.FindStringSubmatch(line); hm != nil {
			depth := len(hm[1])
			rawText := strings.TrimSpace(hm[2])
			renderedText := p.renderInline(rawText)
			plainText := strings.TrimSpace(mdStripHTMLRegex.ReplaceAllString(p.unstashCode(renderedText), ""))
			slug := slugifyHeading(plainText, p.seenSlugs)
			p.headings = append(p.headings, MarkdownHeading{
				Depth: depth,
				Slug:  slug,
				Text:  plainText,
			})
			out.WriteString(fmt.Sprintf("<h%d id=\"%s\">%s</h%d>\n", depth, slug, renderedText, depth))
			i++
			continue
		}

		// 6. Horizontal rule
		if mdHruleRegex.MatchString(line) {
			out.WriteString("<hr>\n")
			i++
			continue
		}

		// 7. Blockquote (> ...)
		if strings.HasPrefix(trimmed, ">") {
			var qLines []string
			for i < n {
				curTrim := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(curTrim, ">") {
					break
				}
				stripped := strings.TrimPrefix(curTrim, ">")
				if strings.HasPrefix(stripped, " ") {
					stripped = stripped[1:]
				}
				qLines = append(qLines, stripped)
				i++
			}
			out.WriteString("<blockquote>\n" + p.renderBlocks(qLines) + "</blockquote>\n")
			continue
		}

		// 8. GFM Pipe Table
		if i+1 < n && strings.Contains(line, "|") && isTableSeparatorRow(lines[i+1]) {
			headerCells := splitTableRow(line)
			aligns := parseTableAlignments(lines[i+1])
			i += 2
			var rows [][]string
			for i < n && strings.TrimSpace(lines[i]) != "" && strings.Contains(lines[i], "|") {
				rows = append(rows, splitTableRow(lines[i]))
				i++
			}
			out.WriteString(p.renderTable(headerCells, aligns, rows))
			out.WriteByte('\n')
			continue
		}

		// 9. Lists (unordered / ordered, with nested indentation & GFM task items)
		if ul := mdULRegex.FindStringSubmatch(line); ul != nil {
			htmlList, nextIdx := p.renderList(lines, i, false)
			out.WriteString(htmlList)
			i = nextIdx
			continue
		}
		if ol := mdOLRegex.FindStringSubmatch(line); ol != nil {
			htmlList, nextIdx := p.renderList(lines, i, true)
			out.WriteString(htmlList)
			i = nextIdx
			continue
		}

		// 10. Raw HTML block passthrough (single-line or simple block starting with lowercase HTML tag / comment)
		if isRawHTMLBlockStart(trimmed) {
			var htmlLines []string
			for i < n && strings.TrimSpace(lines[i]) != "" {
				htmlLines = append(htmlLines, lines[i])
				i++
			}
			rawHTML := strings.Join(htmlLines, "\n")
			if !p.allowMdhx {
				rawHTML = strings.ReplaceAll(rawHTML, "<?", "&lt;?")
			}
			out.WriteString(rawHTML + "\n")
			continue
		}

		// 11. Paragraph (collect consecutive non-block lines)
		var pLines []string
		for i < n {
			cur := lines[i]
			curTrim := strings.TrimSpace(cur)
			if curTrim == "" {
				break
			}
			if len(pLines) > 0 && isParagraphInterrupt(cur, curTrim, p.allowMdhx) {
				break
			}
			pLines = append(pLines, strings.TrimSpace(cur))
			i++
		}
		paraHTML := p.renderInline(strings.Join(pLines, "\n"))
		if p.excerpt == "" {
			plain := strings.TrimSpace(mdStripHTMLRegex.ReplaceAllString(p.unstashCode(paraHTML), ""))
			if plain != "" && !strings.HasPrefix(plain, "___PPHLX_MD_PROTECT_") {
				if len(plain) > 180 {
					plain = strings.TrimSpace(plain[:180]) + "..."
				}
				p.excerpt = plain
			}
		}
		out.WriteString("<p>" + paraHTML + "</p>\n")
	}

	return out.String()
}

func isRawHTMLBlockStart(trimmed string) bool {
	if strings.HasPrefix(trimmed, "<!--") {
		return true
	}
	if !strings.HasPrefix(trimmed, "<") || len(trimmed) < 2 {
		return false
	}
	second := trimmed[1]
	if second == '/' {
		return len(trimmed) > 2 && unicode.IsLower(rune(trimmed[2]))
	}
	if !unicode.IsLower(rune(second)) {
		return false
	}
	// Exclude autolinks like <https://...>
	if strings.HasPrefix(trimmed, "<http://") || strings.HasPrefix(trimmed, "<https://") {
		return false
	}
	return true
}

func isParagraphInterrupt(line, trimmed string, allowMdhx bool) bool {
	if mdFenceOpenRegex.MatchString(line) ||
		mdDirectiveOpenRegex.MatchString(trimmed) ||
		mdATXHeadingRegex.MatchString(line) ||
		mdHruleRegex.MatchString(line) ||
		strings.HasPrefix(trimmed, ">") ||
		mdULRegex.MatchString(line) ||
		mdOLRegex.MatchString(line) {
		return true
	}
	if allowMdhx && (mdCompSelfCloseRegex.MatchString(trimmed) || mdCompTagOpenRegex.MatchString(trimmed) ||
		(strings.HasPrefix(trimmed, "___PPHLX_MD_PROTECT_") && strings.HasSuffix(trimmed, "___"))) {
		return true
	}
	return false
}

func (p *mdParser) renderList(lines []string, start int, ordered bool) (string, int) {
	tag := "ul"
	if ordered {
		tag = "ol"
	}

	getMatch := func(l string) (indent int, content string, ok bool) {
		if ordered {
			if m := mdOLRegex.FindStringSubmatch(l); m != nil {
				return len(m[1]), m[3], true
			}
			return 0, "", false
		}
		if m := mdULRegex.FindStringSubmatch(l); m != nil {
			return len(m[1]), m[3], true
		}
		return 0, "", false
	}

	baseIndent, _, ok := getMatch(lines[start])
	if !ok {
		return "", start
	}

	var out strings.Builder
	out.WriteString("<" + tag + ">\n")
	i := start
	n := len(lines)

	for i < n {
		cur := lines[i]
		if strings.TrimSpace(cur) == "" {
			// Stop list on blank line unless next non-blank line continues same list at >= baseIndent
			peek := i + 1
			for peek < n && strings.TrimSpace(lines[peek]) == "" {
				peek++
			}
			if peek >= n {
				i = peek
				break
			}
			pInd, _, pOk := getMatch(lines[peek])
			if !pOk || pInd < baseIndent {
				i = peek
				break
			}
			i = peek
			continue
		}

		ind, content, matched := getMatch(cur)
		if !matched {
			// Check if it's a nested list of the opposite kind
			if ul := mdULRegex.FindStringSubmatch(cur); ul != nil && len(ul[1]) > baseIndent {
				sub, nextIdx := p.renderList(lines, i, false)
				out.WriteString(sub)
				i = nextIdx
				continue
			}
			if ol := mdOLRegex.FindStringSubmatch(cur); ol != nil && len(ol[1]) > baseIndent {
				sub, nextIdx := p.renderList(lines, i, true)
				out.WriteString(sub)
				i = nextIdx
				continue
			}
			break
		}
		if ind < baseIndent {
			break
		}
		if ind > baseIndent {
			sub, nextIdx := p.renderList(lines, i, ordered)
			out.WriteString(sub)
			i = nextIdx
			continue
		}

		// Task checkbox item
		var itemHTML string
		if tm := mdTaskRegex.FindStringSubmatch(content); tm != nil {
			checked := ""
			if strings.EqualFold(tm[1], "x") {
				checked = " checked"
			}
			itemHTML = fmt.Sprintf(`<input type="checkbox" disabled%s> %s`, checked, p.renderInline(tm[2]))
		} else {
			itemHTML = p.renderInline(content)
		}

		i++
		// Peek ahead for nested sub-list lines indented deeper than baseIndent
		var nested strings.Builder
		for i < n && strings.TrimSpace(lines[i]) != "" {
			if ul := mdULRegex.FindStringSubmatch(lines[i]); ul != nil && len(ul[1]) > baseIndent {
				sub, nextIdx := p.renderList(lines, i, false)
				nested.WriteString(sub)
				i = nextIdx
				continue
			}
			if ol := mdOLRegex.FindStringSubmatch(lines[i]); ol != nil && len(ol[1]) > baseIndent {
				sub, nextIdx := p.renderList(lines, i, true)
				nested.WriteString(sub)
				i = nextIdx
				continue
			}
			break
		}

		if nested.Len() > 0 {
			out.WriteString("<li>" + itemHTML + "\n" + nested.String() + "</li>\n")
		} else {
			out.WriteString("<li>" + itemHTML + "</li>\n")
		}
	}

	out.WriteString("</" + tag + ">\n")
	return out.String(), i
}

func defaultDirectiveTitle(kind string) string {
	switch kind {
	case "note":
		return "Note"
	case "tip":
		return "Tip"
	case "caution":
		return "Caution"
	case "warning":
		return "Warning"
	case "danger":
		return "Danger"
	case "info":
		return "Info"
	default:
		if len(kind) == 0 {
			return "Note"
		}
		return strings.ToUpper(kind[:1]) + kind[1:]
	}
}

func renderCodeFence(info string, codeLines []string) string {
	lang := ""
	title := ""
	highlights := make(map[int]bool)

	if info != "" {
		fields := strings.Fields(info)
		if len(fields) > 0 && !strings.Contains(fields[0], "=") && !strings.HasPrefix(fields[0], "{") {
			lang = fields[0]
		}
		if tm := mdCodeTitleRegex.FindStringSubmatch(info); tm != nil {
			switch {
			case tm[1] != "":
				title = tm[1]
			case tm[2] != "":
				title = tm[2]
			default:
				title = tm[3]
			}
		}
		if hl := mdCodeHighlightRegex.FindStringSubmatch(info); hl != nil {
			highlights = parseHighlightLines(hl[1])
		}
	}

	var body strings.Builder
	if len(highlights) > 0 {
		for idx, cl := range codeLines {
			lineNum := idx + 1
			escaped := html.EscapeString(cl)
			if highlights[lineNum] {
				body.WriteString(`<span class="line highlight">` + escaped + "</span>\n")
			} else {
				body.WriteString(`<span class="line">` + escaped + "</span>\n")
			}
		}
	} else {
		body.WriteString(html.EscapeString(strings.Join(codeLines, "\n")))
	}

	langClass := ""
	langAttr := ""
	if lang != "" {
		langEsc := html.EscapeString(lang)
		langClass = ` class="language-` + langEsc + `"`
		langAttr = ` data-lang="` + langEsc + `"`
	}

	pre := fmt.Sprintf("<pre%s><code%s>%s</code></pre>", langAttr, langClass, body.String())
	if title != "" {
		return fmt.Sprintf(
			`<div class="pphlx-code-block"%s data-title="%s"><div class="pphlx-code-title">%s</div>%s</div>`,
			langAttr,
			html.EscapeString(title),
			html.EscapeString(title),
			pre,
		)
	}
	return pre
}

func parseHighlightLines(spec string) map[int]bool {
	set := make(map[int]bool)
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if dash := strings.IndexByte(part, '-'); dash > 0 {
			a, err1 := strconv.Atoi(strings.TrimSpace(part[:dash]))
			b, err2 := strconv.Atoi(strings.TrimSpace(part[dash+1:]))
			if err1 == nil && err2 == nil && a <= b {
				for ln := a; ln <= b; ln++ {
					set[ln] = true
				}
			}
		} else if v, err := strconv.Atoi(part); err == nil {
			set[v] = true
		}
	}
	return set
}

func splitTableRow(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")

	var cells []string
	var buf strings.Builder
	inCode := false
	for i := 0; i < len(t); i++ {
		c := t[i]
		// Respect escaped pipe (\|) inside table cells
		if c == '\\' && i+1 < len(t) && t[i+1] == '|' {
			buf.WriteByte('|')
			i++
			continue
		}
		if c == '`' {
			inCode = !inCode
			buf.WriteByte(c)
			continue
		}
		if c == '|' && !inCode {
			cells = append(cells, strings.TrimSpace(buf.String()))
			buf.Reset()
			continue
		}
		buf.WriteByte(c)
	}
	cells = append(cells, strings.TrimSpace(buf.String()))
	return cells
}

func isTableSeparatorRow(line string) bool {
	if !strings.Contains(line, "|") && !strings.Contains(line, "-") {
		return false
	}
	cells := splitTableRow(line)
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		if !mdTableSepCellRegex.MatchString(c) {
			return false
		}
	}
	return true
}

func parseTableAlignments(line string) []string {
	cells := splitTableRow(line)
	aligns := make([]string, len(cells))
	for i, c := range cells {
		left := strings.HasPrefix(c, ":")
		right := strings.HasSuffix(c, ":")
		switch {
		case left && right:
			aligns[i] = "center"
		case right:
			aligns[i] = "right"
		case left:
			aligns[i] = "left"
		}
	}
	return aligns
}

func (p *mdParser) renderTable(headers []string, aligns []string, rows [][]string) string {
	var out strings.Builder
	out.WriteString("<table>\n<thead>\n<tr>")
	for i, h := range headers {
		alignAttr := ""
		if i < len(aligns) && aligns[i] != "" {
			alignAttr = fmt.Sprintf(` style="text-align:%s"`, aligns[i])
		}
		out.WriteString(fmt.Sprintf("<th%s>%s</th>", alignAttr, p.renderInline(h)))
	}
	out.WriteString("</tr>\n</thead>\n")
	if len(rows) > 0 {
		out.WriteString("<tbody>\n")
		for _, r := range rows {
			out.WriteString("<tr>")
			for i := range headers {
				cell := ""
				if i < len(r) {
					cell = r[i]
				}
				alignAttr := ""
				if i < len(aligns) && aligns[i] != "" {
					alignAttr = fmt.Sprintf(` style="text-align:%s"`, aligns[i])
				}
				out.WriteString(fmt.Sprintf("<td%s>%s</td>", alignAttr, p.renderInline(cell)))
			}
			out.WriteString("</tr>\n")
		}
		out.WriteString("</tbody>\n")
	}
	out.WriteString("</table>")
	return out.String()
}

// renderInline handles inline Markdown formatting while preserving inline code spans and .mdhx protected tokens.
func (p *mdParser) renderInline(src string) string {
	// Stash inline code spans so their contents are never formatted as bold/italic/links
	var stashed []string
	stash := func(val string) string {
		idx := len(stashed)
		stashed = append(stashed, val)
		return fmt.Sprintf("\x00INLINE%d\x00", idx)
	}

	out := mdInlineCodeRegex.ReplaceAllStringFunc(src, func(m string) string {
		sub := mdInlineCodeRegex.FindStringSubmatch(m)
		return stash(p.stashCode("<code>" + html.EscapeString(sub[2]) + "</code>"))
	})

	// Images before links
	out = mdImageRegex.ReplaceAllStringFunc(out, func(m string) string {
		sub := mdImageRegex.FindStringSubmatch(m)
		alt := html.EscapeString(sub[1])
		url := html.EscapeString(sub[2])
		title := ""
		if sub[3] != "" {
			title = fmt.Sprintf(` title="%s"`, html.EscapeString(sub[3]))
		}
		return stash(fmt.Sprintf(`<img src="%s" alt="%s"%s>`, url, alt, title))
	})

	// Links
	out = mdLinkRegex.ReplaceAllStringFunc(out, func(m string) string {
		sub := mdLinkRegex.FindStringSubmatch(m)
		label := p.renderSimpleEmphasis(sub[1])
		url := html.EscapeString(sub[2])
		title := ""
		if sub[3] != "" {
			title = fmt.Sprintf(` title="%s"`, html.EscapeString(sub[3]))
		}
		return stash(fmt.Sprintf(`<a href="%s"%s>%s</a>`, url, title, label))
	})

	// Autolinks <https://...>
	out = mdAutolinkRegex.ReplaceAllStringFunc(out, func(m string) string {
		sub := mdAutolinkRegex.FindStringSubmatch(m)
		url := html.EscapeString(sub[1])
		return stash(fmt.Sprintf(`<a href="%s">%s</a>`, url, url))
	})

	out = p.renderSimpleEmphasis(out)

	// In plain .md, prevent any literal <? from becoming executable PHP
	if !p.allowMdhx {
		out = strings.ReplaceAll(out, "<?", "&lt;?")
	}

	// Restore stashed spans
	for i, val := range stashed {
		out = strings.ReplaceAll(out, fmt.Sprintf("\x00INLINE%d\x00", i), val)
	}
	return out
}

func (p *mdParser) renderSimpleEmphasis(s string) string {
	out := mdBoldAsteriskRegex.ReplaceAllString(s, "<strong>$1</strong>")
	out = mdBoldUnderscoreRe.ReplaceAllString(out, "<strong>$1</strong>")
	out = mdStrikeRegex.ReplaceAllString(out, "<del>$1</del>")
	out = mdItalicAsteriskRe.ReplaceAllString(out, "<em>$1</em>")
	out = mdItalicUnderscoreRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := mdItalicUnderscoreRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return m
		}
		prefix := ""
		if len(m) > 0 && m[0] != '_' {
			prefix = m[:1]
		}
		suffix := ""
		if len(m) > 0 && m[len(m)-1] != '_' {
			suffix = m[len(m)-1:]
		}
		return prefix + "<em>" + sub[1] + "</em>" + suffix
	})
	return out
}

func sortMarkdownManifest(items []MarkdownMeta) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].URL < items[j].URL
	})
}

// buildMarkdownManifest scans srcDir in memory for .md / .mdhx pages (used by `pphlx dev`
// to serve a live /content-manifest.json without writing to dist/).
func buildMarkdownManifest(srcDir string, outExt string, ignorePatterns []string) []MarkdownMeta {
	var items []MarkdownMeta
	if !projectFileExists(srcDir) {
		return items
	}
	_ = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		relPath, relErr := filepath.Rel(srcDir, path)
		if relErr != nil {
			return nil
		}
		if isPphlxIgnored(relPath, ignorePatterns) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			dirName := info.Name()
			if relPath != "." && (dirName == "node_modules" || dirName == "dist" || dirName == ".git" || dirName == ".vscode" || dirName == "storage" || strings.HasPrefix(dirName, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !isMarkdownFile(info.Name()) {
			return nil
		}
		rawBytes, readErr := readProjectFile(path)
		if readErr != nil {
			return nil
		}
		isMdhx := isMdhxFile(info.Name())
		fm, body := parseFrontmatter(string(rawBytes))
		p := &mdParser{
			allowMdhx:  isMdhx,
			seenSlugs:  make(map[string]int),
			codeBlocks: make(map[string]string),
		}
		_ = p.renderBlocks(strings.Split(body, "\n"))

		cleanSlug := strings.ReplaceAll(relPath, "\\", "/")
		cleanSlug = trimTemplateExt(cleanSlug)
		if cleanSlug == "index" {
			cleanSlug = ""
		} else if strings.HasSuffix(cleanSlug, "/index") {
			cleanSlug = strings.TrimSuffix(cleanSlug, "/index")
		}
		pageURL := "/"
		if cleanSlug != "" {
			pageURL = "/" + cleanSlug + outExt
		}
		format := "md"
		if isMdhx {
			format = "mdhx"
		}
		items = append(items, MarkdownMeta{
			Slug:        cleanSlug,
			URL:         pageURL,
			Source:      strings.ReplaceAll(relPath, "\\", "/"),
			Format:      format,
			Title:       frontmatterString(fm, "title"),
			Description: frontmatterString(fm, "description"),
			Frontmatter: fm,
			Headings:    p.headings,
			Excerpt:     p.excerpt,
		})
		return nil
	})
	sortMarkdownManifest(items)
	return items
}
