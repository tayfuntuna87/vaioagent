package main

import (
	"strings"
	"testing"
)

func TestParseMarkdown(t *testing.T) {
	src := "## Başlık\n**TCP 5900** portuna izin ver, `192.168.1.119` IP'si.\n*Dikkat* et!\n- Birinci öğe\n```cmd\necho VAIO\n```"
	spans := parseMarkdown(src)
	plain := markdownPlainText(spans)

	if strings.Contains(plain, "**") || strings.Contains(plain, "`") || strings.Contains(plain, "## ") || strings.Contains(plain, "```") {
		t.Fatalf("expected raw markdown markers to be stripped, got:\n%s", plain)
	}
	if !strings.Contains(plain, "• Birinci öğe") {
		t.Fatalf("expected bullet list item, got:\n%s", plain)
	}

	seen := map[mdStyle]bool{}
	for _, sp := range spans {
		seen[sp.Style] = true
	}
	for _, want := range []mdStyle{mdHeading, mdBold, mdCode, mdItalic, mdCodeBlock} {
		if !seen[want] {
			t.Fatalf("missing expected style %d in %+v", want, spans)
		}
	}
}
