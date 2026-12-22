package main

import (
	"strings"
	"testing"
)

func TestI18nRowsComplete(t *testing.T) {
	for _, r := range i18nRows {
		for i, v := range r {
			if v == "" {
				t.Fatalf("missing %s translation for %q", guiLangs[i].Code, r[0])
			}
			for _, verb := range []string{"%d", "%s", "%%"} {
				if strings.Count(v, verb) != strings.Count(r[0], verb) {
					t.Errorf("verb %s mismatch in %s for %q", verb, guiLangs[i].Code, r[0])
				}
			}
		}
	}
}

func TestTranslateFallback(t *testing.T) {
	old := curLang
	defer func() { curLang = old }()
	setLang("tr")
	if T("Send") != "Gönder" {
		t.Fatal("tr translation")
	}
	if T("not in table") != "not in table" {
		t.Fatal("fallback")
	}
	setLang("xx")
	if curLang != "tr" {
		t.Fatal("invalid language must be ignored")
	}
	setLang("en")
	if T("Send") != "Send" {
		t.Fatal("english default")
	}
}
