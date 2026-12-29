package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeLocalBaseURL(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1:1235":            "http://127.0.0.1:1235/v1",
		"http://127.0.0.1:1235":     "http://127.0.0.1:1235/v1",
		"http://127.0.0.1:1235/v1/": "http://127.0.0.1:1235/v1",
		"192.168.1.44:11434":        "http://192.168.1.44:11434/v1",
		"https://ai.local:8443/api": "https://ai.local:8443/api",
	}
	for in, want := range cases {
		got, err := normalizeLocalBaseURL(in)
		if err != nil || got != want {
			t.Fatalf("normalizeLocalBaseURL(%q) = (%q, %v), want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "ftp://127.0.0.1:1235", "http://127.0.0.1:1235?x=1"} {
		if _, err := normalizeLocalBaseURL(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestLocalCustomModelCompleteAndReasoning(t *testing.T) {
	var seenAuth, seenModel, seenHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]string{{"id": "qwen4-35b-a3b"}},
			})
			return
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		seenAuth = r.Header.Get("Authorization")
		seenHeader = r.Header.Get("x-opencode-session")
		var req struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		seenModel = req.Model
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{
					"role":              "assistant",
					"reasoning_content": "Let me check carefully.",
					"content":           "Done!",
				},
			}},
		})
	}))
	defer srv.Close()

	// Probe /v1/models
	models, normURL, err := fetchLocalServerModels(strings.TrimPrefix(srv.URL, "http://"), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0] != "qwen4-35b-a3b" {
		t.Fatalf("unexpected models: %v", models)
	}

	defer setCustomModels(nil)
	setCustomModels([]customModel{{Name: "Qwen4 Local", ModelID: "qwen4-35b-a3b", BaseURL: normURL}})

	msg, err := complete(config{Model: "qwen4-35b-a3b"}, []message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if seenAuth != "Bearer local" || seenModel != "qwen4-35b-a3b" || seenHeader != "" {
		t.Fatalf("unexpected request: auth=%q model=%q x-opencode-session=%q", seenAuth, seenModel, seenHeader)
	}
	if msg.Reason != "Let me check carefully." || msg.Content != "Done!" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	formatted := formatAssistantReply(msg)
	if !strings.Contains(formatted, "Reasoning") || !strings.Contains(formatted, "Let me check carefully.") || !strings.Contains(formatted, "Done!") {
		t.Fatalf("unexpected formatted reply: %q", formatted)
	}

	// Test inline <think> extraction too
	thinkMsg := formatAssistantReply(message{Content: "<think>step 1</think>\nFinal answer"})
	if !strings.Contains(thinkMsg, "step 1") || !strings.Contains(thinkMsg, "Final answer") || strings.Contains(thinkMsg, "<think>") {
		t.Fatalf("unexpected <think> formatting: %q", thinkMsg)
	}
}

func TestCustomModelOrderAndFreshSession(t *testing.T) {
	defer setCustomModels(nil)
	prefs := defaultUIPrefs()
	prefs.Model = "qwen4-35b-a3b"
	prefs.CustomModels = []customModel{{
		Name:    "Qwen4 Local",
		ModelID: "qwen4-35b-a3b",
		BaseURL: "http://127.0.0.1:1235/v1",
	}}
	st := newUIState(`C:\proj`, "", prefs)
	if len(st.ModelIDs) == 0 || st.ModelIDs[0] != "qwen4-35b-a3b" || st.Models[0] != "Qwen4 Local" {
		t.Fatalf("expected custom model first, got %v / %v", st.Models, st.ModelIDs)
	}
	if st.activeModelID() != "qwen4-35b-a3b" {
		t.Fatalf("expected active model qwen4-35b-a3b, got %q", st.activeModelID())
	}
	st.fresh()
	if st.activeModelID() != "qwen4-35b-a3b" || !st.activeProviderReady() {
		t.Fatalf("expected fresh session to preserve ready custom model, got %q ready=%v", st.activeModelID(), st.activeProviderReady())
	}
}
