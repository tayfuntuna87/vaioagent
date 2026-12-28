package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	geminiOpenAIBase     = "https://generativelanguage.googleapis.com/v1beta/openai"
	geminiModelsAPI      = "https://generativelanguage.googleapis.com/v1beta/models"
	openCodeZenModelsAPI = "https://opencode.ai/zen/v1/models"
	openCodeFreeBaseURL  = "https://opencode.ai/inference/openai/v1"
)

var (
	freeModelsMu       sync.RWMutex
	freeModelEndpoints = map[string]string{}
)

func isFreeOpenCodeModel(modelID string) bool {
	id := strings.ToLower(strings.TrimSpace(modelID))
	if id == "" {
		return false
	}
	freeModelsMu.RLock()
	_, ok := freeModelEndpoints[id]
	freeModelsMu.RUnlock()
	if ok {
		return true
	}
	return strings.HasSuffix(id, "-free") || id == "big-pickle"
}

func freeModelBaseURL(modelID string) string {
	id := strings.ToLower(strings.TrimSpace(modelID))
	freeModelsMu.RLock()
	u := freeModelEndpoints[id]
	freeModelsMu.RUnlock()
	if u != "" {
		return strings.TrimRight(u, "/")
	}
	return openCodeFreeBaseURL
}

func fetchOpenCodeFreeModels() ([]geminiModelItem, error) {
	return fetchOpenCodeFreeModelsFrom(openCodeZenModelsAPI)
}

func fetchOpenCodeFreeModelsFrom(endpoint string) ([]geminiModelItem, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "vaio-agent/"+normalizeVersion(appVersion))
	res, err := geminiHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	return parseOpenCodeFreeModelsJSON(body)
}

func parseOpenCodeFreeModelsJSON(body []byte) ([]geminiModelItem, error) {
	var raw struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Cost struct {
				Text struct {
					Input  struct{ Price *float64 `json:"price"` } `json:"input"`
					Output struct{ Price *float64 `json:"price"` } `json:"output"`
				} `json:"text"`
			} `json:"cost"`
			API map[string]struct {
				BaseURL string `json:"base_url"`
			} `json:"api"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid models response")
	}
	var out []geminiModelItem
	seen := map[string]bool{}
	freeModelsMu.Lock()
	for _, m := range raw.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" || seen[id] {
			continue
		}
		if m.Cost.Text.Input.Price == nil || m.Cost.Text.Output.Price == nil {
			continue
		}
		if *m.Cost.Text.Input.Price != 0 || *m.Cost.Text.Output.Price != 0 {
			continue
		}
		cc, ok := m.API["chat-completions"]
		if !ok || !strings.HasPrefix(cc.BaseURL, "https://") {
			continue
		}
		seen[id] = true
		freeModelEndpoints[strings.ToLower(id)] = strings.TrimRight(cc.BaseURL, "/")
		name := strings.TrimSpace(m.Name)
		if name == "" {
			name = id
		}
		if !strings.Contains(strings.ToLower(name), "free") {
			name += " (Free)"
		}
		out = append(out, geminiModelItem{ID: id, Name: name})
	}
	freeModelsMu.Unlock()
	return out, nil
}

type geminiModelItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var defaultGeminiModels = []geminiModelItem{
	{ID: "gemini-4-hydrogen", Name: "Gemini 4 Hydrogen"},
	{ID: "gemini-4-neon", Name: "Gemini 4 Neon"},
	{ID: "gemini-4-carbon", Name: "Gemini 4 Carbon"},
	{ID: "gemini-3.5-flash-lite", Name: "Gemini 3.5 Flash-Lite"},
}

func isGeminiModel(modelID string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(modelID)), "gemini-")
}

var geminiHTTPClient = &http.Client{
	Timeout: 20 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	},
}

func fetchGeminiModels(apiKey string) ([]geminiModelItem, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("Gemini API key missing")
	}
	u := geminiModelsAPI + "?key=" + url.QueryEscape(apiKey) + "&pageSize=100"
	return fetchGeminiModelsFrom(u)
}

func fetchGeminiModelsFrom(endpoint string) ([]geminiModelItem, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "vaio-agent/"+normalizeVersion(appVersion))
	res, err := geminiHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	return parseGeminiModelsJSON(body)
}

func isDiscontinuedGeminiModel(id, displayName, description string) bool {
	low := strings.ToLower(strings.TrimSpace(id))
	legacyPrefixes := []string{
		"gemini-1.0", "gemini-1.5", "gemini-2.0",
		"gemini-pro", "gemini-ultra", "gemini-exp-",
	}
	for _, p := range legacyPrefixes {
		if strings.HasPrefix(low, p) {
			return true
		}
	}
	meta := strings.ToLower(displayName + " " + description)
	markers := []string{
		"deprecated", "discontinued", "shut down", "shutdown",
		"retired", "no longer available", "end of life",
	}
	for _, m := range markers {
		if strings.Contains(meta, m) {
			return true
		}
	}
	return false
}

func parseGeminiModelsJSON(body []byte) ([]geminiModelItem, error) {
	var raw struct {
		Models []struct {
			Name                       string   `json:"name"`
			DisplayName                string   `json:"displayName"`
			Description                string   `json:"description"`
			SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid models response")
	}
	var out []geminiModelItem
	seen := map[string]bool{}
	for _, m := range raw.Models {
		id := strings.TrimPrefix(strings.TrimSpace(m.Name), "models/")
		low := strings.ToLower(id)
		if !strings.HasPrefix(low, "gemini-") {
			continue
		}
		if isDiscontinuedGeminiModel(id, m.DisplayName, m.Description) {
			continue
		}
		// Skip non-chat/media-only/embedding models
		if strings.Contains(low, "embedding") || strings.Contains(low, "imagen") ||
			strings.Contains(low, "veo") || strings.Contains(low, "tts") ||
			strings.Contains(low, "audio") || strings.Contains(low, "aqa") ||
			strings.Contains(low, "robotics") || strings.Contains(low, "bisociate") {
			continue
		}
		supportsGen := false
		for _, meth := range m.SupportedGenerationMethods {
			if meth == "generateContent" {
				supportsGen = true
				break
			}
		}
		if !supportsGen || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(m.DisplayName)
		if name == "" {
			name = id
		}
		out = append(out, geminiModelItem{ID: id, Name: name})
	}
	// Sort newest Gemini versions first (descending lexicographical puts 4 > 3.8 > 3.5 > 2.5)
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID > out[j].ID
	})
	return out, nil
}
