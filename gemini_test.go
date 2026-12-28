package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsGeminiModel(t *testing.T) {
	if !isGeminiModel("gemini-4-hydrogen") || !isGeminiModel("GEMINI-3.5-flash-lite") {
		t.Fatal("expected gemini models to be recognized")
	}
	if isGeminiModel("deepseek-v4.1-flash") || isGeminiModel("kimi-k3") {
		t.Fatal("expected non-gemini models not to match")
	}
}

func TestFetchGeminiModelsFromMock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"models": [
				{"name":"models/gemini-4-hydrogen","displayName":"Gemini 4 Hydrogen","supportedGenerationMethods":["generateContent"]},
				{"name":"models/gemini-4-neon","displayName":"Gemini 4 Neon","supportedGenerationMethods":["generateContent"]},
				{"name":"models/gemini-1.5-pro","displayName":"Gemini 1.5 Pro","supportedGenerationMethods":["generateContent"]},
				{"name":"models/gemini-2.0-flash","displayName":"Gemini 2.0 Flash","description":"Deprecated model","supportedGenerationMethods":["generateContent"]},
				{"name":"models/gemini-embedding-001","displayName":"Gemini Embedding","supportedGenerationMethods":["embedContent"]},
				{"name":"models/gemini-3.5-flash-lite","displayName":"Gemini 3.5 Flash-Lite","supportedGenerationMethods":["generateContent"]}
			]
		}`))
	}))
	defer srv.Close()

	list, err := fetchGeminiModelsFrom(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 chat models, got %d: %+v", len(list), list)
	}
	if list[0].ID != "gemini-4-neon" || list[1].ID != "gemini-4-hydrogen" || list[2].ID != "gemini-3.5-flash-lite" {
		t.Fatalf("unexpected order: %+v", list)
	}
}

func TestParseOpenCodeFreeModelsJSON(t *testing.T) {
	sample := []byte(`{
		"data": [
			{"id":"deepseek-v4.1-flash-free","name":"DeepSeek V4.1 Flash Free","cost":{"text":{"input":{"price":0},"output":{"price":0}}},"api":{"chat-completions":{"base_url":"https://opencode.ai/inference/openai/v1"}}},
			{"id":"paid-model","name":"Paid Model","cost":{"text":{"input":{"price":2},"output":{"price":8}}},"api":{"chat-completions":{"base_url":"https://opencode.ai/inference/go/openai/v1"}}}
		]
	}`)
	list, err := parseOpenCodeFreeModelsJSON(sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 || list[0].ID != "deepseek-v4.1-flash-free" {
		t.Fatalf("unexpected free list: %+v", list)
	}
	if !isFreeOpenCodeModel("deepseek-v4.1-flash-free") {
		t.Fatal("expected free model to be detected")
	}
}
