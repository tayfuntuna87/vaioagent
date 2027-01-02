package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillsSaveExpandDelete(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("APPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	skillsMu.Lock()
	skillsInit = false
	userSkills = nil
	skillsMu.Unlock()

	if _, err := saveUserSkill("/Örnekİşlem", "Test desc", "Run ls and summarize."); err != nil {
		t.Fatalf("saveUserSkill failed: %v", err)
	}
	p, _ := skillsFilePath()
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("expected skills file at %s: %v", filepath.Base(p), err)
	}

	exp, name, ok := expandSkillInput("/örnekişlem extra note")
	if !ok || name != "/örnekişlem" {
		t.Fatalf("expected match for /örnekişlem, got ok=%v name=%q", ok, name)
	}
	if !strings.Contains(exp, "Run ls and summarize.") || !strings.Contains(exp, "extra note") {
		t.Fatalf("unexpected expansion: %q", exp)
	}

	goalExp, goalName, goalOK := expandSkillInput("/goal fix all bugs")
	if !goalOK || goalName != "/goal" || !strings.Contains(goalExp, "GOAL MODE") {
		t.Fatalf("expected /goal built-in expansion, got ok=%v name=%q exp=%q", goalOK, goalName, goalExp)
	}

	if _, err := renameUserSkill("örnekişlem", "yeniislem"); err != nil {
		t.Fatalf("renameUserSkill failed: %v", err)
	}
	if _, _, ok := expandSkillInput("/yeniislem"); !ok {
		t.Fatalf("expected /yeniislem after rename")
	}
	if !deleteUserSkill("yeniislem") {
		t.Fatalf("expected deleteUserSkill to succeed")
	}
}
