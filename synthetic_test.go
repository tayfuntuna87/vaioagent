package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsSyntheticModelAndMapping(t *testing.T) {
	if !isSyntheticModel("syn:large:text") || !isSyntheticModel("synthetic/hf:deepseek-ai/DeepSeek-V3") {
		t.Fatal("expected synthetic models to be detected")
	}
	if isSyntheticModel("deepseek-v4.1-flash") || isSyntheticModel("gemini-4-hydrogen") {
		t.Fatal("expected non-synthetic models not to match")
	}
	if got := syntheticAPIModelID("synthetic/hf:deepseek-ai/DeepSeek-V3"); got != "hf:deepseek-ai/DeepSeek-V3" {
		t.Fatalf("unexpected mapped API model ID: %q", got)
	}
	if got := syntheticAPIModelID("syn:large:text"); got != "syn:large:text" {
		t.Fatalf("unexpected alias model ID: %q", got)
	}
}

func TestFetchSyntheticModelsFromMock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer syn-test-key" {
			http.Error(w, "unauthorized", 401)
			return
		}
		_, _ = w.Write([]byte(`{
			"data": [
				{"id":"syn:large:text","name":"Synthetic Large Text"},
				{"id":"deepseek-v4.1-flash","name":"DeepSeek V4.1 Flash"},
				{"id":"bge-large-embedding","name":"Embedding"}
			]
		}`))
	}))
	defer srv.Close()

	list, err := fetchSyntheticModelsFrom(srv.URL, "syn-test-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 chat models, got %d: %+v", len(list), list)
	}
	// Verify collision-safe prefixing for models without syn: prefix
	foundPrefixed := false
	for _, m := range list {
		if m.ID == "synthetic/deepseek-v4.1-flash" {
			foundPrefixed = true
			if syntheticAPIModelID(m.ID) != "deepseek-v4.1-flash" {
				t.Fatalf("expected API id deepseek-v4.1-flash, got %q", syntheticAPIModelID(m.ID))
			}
		}
	}
	if !foundPrefixed {
		t.Fatalf("expected synthetic/ prefix for colliding model ID, got %+v", list)
	}
}
