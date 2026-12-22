package main

import "strings"

type mdStyle uint8

const (
	mdNormal mdStyle = iota
	mdBold
	mdItalic
	mdBoldItalic
	mdCode
	mdCodeBlock
	mdHeading
	mdQuote
)

type mdSpan struct {
	Text  string
	Style mdStyle
}

// parseMarkdown converts common Markdown syntax (headings, bold, italic,
// bold-italic, inline code, fenced code blocks, bullet lists) into flat
// styled text spans suitable for native RichEdit rendering.
func parseMarkdown(src string) []mdSpan {
	src = strings.ReplaceAll(strings.ReplaceAll(src, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(src, "\n")
	var out []mdSpan
	add := func(text string, style mdStyle) {
		if text == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Style == style {
			out[n-1].Text += text
			return
		}
		out = append(out, mdSpan{Text: text, Style: style})
	}

	inFence := false
	for i, line := range lines {
		if i > 0 {
			if inFence {
				add("\r\n", mdCodeBlock)
			} else {
				add("\r\n", mdNormal)
			}
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			add(line, mdCodeBlock)
			continue
		}
		// Headings (#, ##, ###)
		if strings.HasPrefix(line, "### ") || strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "# ") {
			idx := strings.IndexByte(line, ' ')
			title := strings.TrimSpace(line[idx+1:])
			add(stripInlineMarkers(title), mdHeading)
			continue
		}
		// Blockquote (> text)
		if strings.HasPrefix(trimmed, "> ") {
			add("▎ ", mdHeading)
			parseInlineMarkdown(trimmed[2:], add)
			continue
		}
		// Bullet lists (- item or * item)
		leadSpaces := len(line) - len(strings.TrimLeft(line, " \t"))
		rest := line[leadSpaces:]
		if strings.HasPrefix(rest, "- ") || strings.HasPrefix(rest, "* ") {
			if leadSpaces > 0 {
				add(line[:leadSpaces], mdNormal)
			}
			add("• ", mdBold)
			parseInlineMarkdown(rest[2:], add)
			continue
		}
		// Numbered lists (1. item, 2. item, ...)
		if dot := strings.Index(rest, ". "); dot > 0 && dot <= 4 {
			allDigits := true
			for k := 0; k < dot; k++ {
				if rest[k] < '0' || rest[k] > '9' {
					allDigits = false
					break
				}
			}
			if allDigits {
				if leadSpaces > 0 {
					add(line[:leadSpaces], mdNormal)
				}
				add(rest[:dot+2], mdBold)
				parseInlineMarkdown(rest[dot+2:], add)
				continue
			}
		}
		parseInlineMarkdown(line, add)
	}
	return out
}

func stripInlineMarkers(s string) string {
	var b strings.Builder
	parseInlineMarkdown(s, func(text string, _ mdStyle) {
		b.WriteString(text)
	})
	return b.String()
}

func parseInlineMarkdown(s string, add func(string, mdStyle)) {
	n := len(s)
	i := 0
	for i < n {
		// Inline code: `...`
		if s[i] == '`' {
			if end := strings.IndexByte(s[i+1:], '`'); end >= 0 {
				add(s[i+1:i+1+end], mdCode)
				i += end + 2
				continue
			}
		}
		// Bold + italic: ***...***
		if strings.HasPrefix(s[i:], "***") {
			if end := strings.Index(s[i+3:], "***"); end > 0 {
				add(s[i+3:i+3+end], mdBoldItalic)
				i += end + 6
				continue
			}
		}
		// Bold: **...**
		if strings.HasPrefix(s[i:], "**") {
			if end := strings.Index(s[i+2:], "**"); end > 0 {
				add(s[i+2:i+2+end], mdBold)
				i += end + 4
				continue
			}
		}
		// Italic: *...* (avoid matching standalone bullet or space-padded asterisk)
		if s[i] == '*' && i+1 < n && s[i+1] != ' ' && s[i+1] != '*' {
			if end := strings.IndexByte(s[i+1:], '*'); end > 0 && s[i+end] != ' ' {
				add(s[i+1:i+1+end], mdItalic)
				i += end + 2
				continue
			}
		}
		// Regular character (consume full UTF-8 byte sequence safely)
		next := i + 1
		for next < n && (s[next]&0xC0) == 0x80 {
			next++
		}
		add(s[i:next], mdNormal)
		i = next
	}
}

func markdownPlainText(spans []mdSpan) string {
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	return b.String()
}
