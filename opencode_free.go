package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type modelItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

const (
	openCodeZenModelsAPI = "https://opencode.ai/zen/v1/models"
	openCodeFreeBaseURL  = "https://opencode.ai/inference/openai/v1"
)

var (
	freeModelsMu       sync.RWMutex
	freeModelEndpoints = map[string]string{}
	freeModelsHTTPCli  = &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
	}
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

func fetchOpenCodeFreeModels() ([]modelItem, error) {
	return fetchOpenCodeFreeModelsFrom(openCodeZenModelsAPI)
}

func fetchOpenCodeFreeModelsFrom(endpoint string) ([]modelItem, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "vaio-agent/"+normalizeVersion(appVersion))
	res, err := freeModelsHTTPCli.Do(req)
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

func parseOpenCodeFreeModelsJSON(body []byte) ([]modelItem, error) {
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
	var out []modelItem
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
		out = append(out, modelItem{ID: id, Name: name})
	}
	freeModelsMu.Unlock()
	return out, nil
}
