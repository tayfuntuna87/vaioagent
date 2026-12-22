package main

import (
	"strings"
	"testing"
)

func TestParseMarkdown(t *testing.T) {
	src := "## Başlık\n**TCP 5900** portuna izin ver, `192.168.1.119` IP'si.\n*Dikkat* et!\n> Önemli not\n1. İlk adım\n- Birinci öğe\n```cmd\necho VAIO\n```"
	spans := parseMarkdown(src)
	plain := markdownPlainText(spans)

	if strings.Contains(plain, "**") || strings.Contains(plain, "`") || strings.Contains(plain, "## ") || strings.Contains(plain, "```") {
		t.Fatalf("expected raw markdown markers to be stripped, got:\n%s", plain)
	}
	if !strings.Contains(plain, "• Birinci öğe") || !strings.Contains(plain, "▎ Önemli not") || !strings.Contains(plain, "1. İlk adım") {
		t.Fatalf("expected bullet/quote/numbered list formatting, got:\n%s", plain)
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
