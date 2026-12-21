package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestUIStateTabsAndDelete(t *testing.T) {
	st := newUIState(`C:\proj`, "deepseek-v4.1-flash", defaultUIPrefs())
	st.Items[0].Name = "İlk"
	st.Items[0].Log = []uiMsg{{User: "a", Reply: "b"}}
	st.fresh()
	st.Items[1].Name = "İkinci"
	st.Items[1].Log = []uiMsg{{User: "c", Reply: "d"}}
	st.fresh()
	st.Items[2].Name = "Üçüncü"
	st.Items[2].Log = []uiMsg{{User: "e", Reply: "f"}}

	// Active is 2 (Üçüncü). Delete 0 (İlk) -> active should shift to 1 (still Üçüncü).
	st.deleteSession(0)
	if len(st.Items) != 2 || st.current().Name != "Üçüncü" {
		t.Fatalf("expected Üçüncü active after deleting first, got %d %q", len(st.Items), st.current().Name)
	}
	// Close tab 1 (Üçüncü) -> active becomes 0 (İkinci).
	st.closeTab(st.Active)
	if st.current().Name != "İkinci" {
		t.Fatalf("expected İkinci after closing tab, got %q", st.current().Name)
	}
	// Delete all sessions -> always keeps 1 fresh empty session.
	st.deleteSession(1)
	st.deleteSession(0)
	if len(st.Items) != 1 || len(st.Tabs) != 1 || st.Active != 0 || len(st.current().Log) != 0 {
		t.Fatalf("unexpected state after deleting all: items=%d tabs=%v active=%d", len(st.Items), st.Tabs, st.Active)
	}
}

func TestUIStateZoomAndFilter(t *testing.T) {
	st := newUIState(`C:\proj`, "", defaultUIPrefs())
	if st.setZoom(50) != 75 || st.setZoom(300) != 175 || st.setZoom(120) != 120 {
		t.Fatal("zoom clamping failed")
	}
	if st.scale(100) != 120 || st.scale(10) != 12 {
		t.Fatalf("unexpected scale: %d %d", st.scale(100), st.scale(10))
	}
	st.Items[0].Name = "Hata ayıklama"
	st.Items[0].Log = []uiMsg{{User: "test", Reply: "ok"}}
	st.fresh()
	st.Items[1].Name = "Yeni plan"
	st.Items[1].Log = []uiMsg{{User: "plan", Reply: "tamam"}}
	res := st.filterSessions("hata")
	if len(res) != 1 || res[0] != 0 {
		t.Fatalf("filter failed: %v", res)
	}
}

func TestUIStateExportAndPrefs(t *testing.T) {
	st := newUIState(`C:\proj`, "custom-model", defaultUIPrefs())
	st.current().Log = []uiMsg{{User: "merhaba", Agent: "Kod uzmanı", Reply: "selam", Calls: []string{"list_dir", "read_file"}}}
	md := st.exportMarkdown(0)
	if !strings.Contains(md, "list_dir → read_file") || !strings.Contains(md, "merhaba") {
		t.Fatalf("unexpected markdown: %s", md)
	}
	raw, err := st.exportJSON(0)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []uiMsg
	if json.Unmarshal(raw, &decoded) != nil || len(decoded) != 1 || decoded[0].Reply != "selam" {
		t.Fatalf("unexpected json export: %s", string(raw))
	}

	st.setZoom(130)
	st.Sidebar = false
	st.Memory = "kısa yanıtla"
	st.toggleTool("run_shell")
	st.Jobs = append(st.Jobs, uiJob{Text: "rapor", Time: "09:30"})
	path := filepath.Join(t.TempDir(), "ui_settings.json")
	if err := saveUIPrefs(path, st.prefs()); err != nil {
		t.Fatal(err)
	}
	loaded := loadUIPrefs(path)
	if loaded.Zoom != 130 || loaded.Sidebar || loaded.Model != "custom-model" || loaded.Memory != "kısa yanıtla" || len(loaded.Disabled) != 1 || loaded.Disabled[0] != "run_shell" || len(loaded.Jobs) != 1 {
		t.Fatalf("prefs round-trip mismatch: %+v", loaded)
	}
}

func TestUIStateSessionPersistence(t *testing.T) {
	st := newUIState(`C:\proj`, "deepseek-v4.1-flash", defaultUIPrefs())
	st.current().Name = "Saved chat"
	st.current().Log = []uiMsg{{User: "hello", Agent: "General Assistant", Reply: "world", Calls: []string{"list_dir"}}}
	st.current().History = []message{{Role: "user", Content: "hello"}, {Role: "assistant", Content: "world"}}
	st.fresh()
	st.current().Name = "Second chat"
	st.current().Log = []uiMsg{{User: "ping", Agent: "Code Expert", Reply: "pong"}}

	path := filepath.Join(t.TempDir(), "sessions.json")
	if err := saveSessions(path, st); err != nil {
		t.Fatal(err)
	}

	reloaded := newUIState(`C:\proj`, "deepseek-v4.1-flash", defaultUIPrefs())
	if !loadSessions(path, reloaded) {
		t.Fatal("expected loadSessions to return true")
	}
	if len(reloaded.Items) != 2 || reloaded.Active != 1 || reloaded.Items[0].Name != "Saved chat" || len(reloaded.Items[0].History) != 2 || reloaded.Items[1].Name != "Second chat" {
		t.Fatalf("session persistence mismatch: items=%d active=%d", len(reloaded.Items), reloaded.Active)
	}
}
