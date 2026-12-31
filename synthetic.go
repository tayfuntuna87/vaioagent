package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	syntheticOpenAIBase = "https://api.synthetic.new/openai/v1"
	syntheticModelsAPI  = "https://api.synthetic.new/openai/v1/models"
	syntheticIDPrefix   = "synthetic/"
)

var defaultSyntheticModels = []geminiModelItem{
	{ID: "syn:large:text", Name: "Synthetic Large Text"},
	{ID: "syn:small:text", Name: "Synthetic Small Text"},
	{ID: "syn:large:vision", Name: "Synthetic Large Vision"},
	{ID: "syn:small:vision", Name: "Synthetic Small Vision"},
}

var (
	syntheticMu      sync.RWMutex
	syntheticAPIIDs  = map[string]string{}
	syntheticHTTPCli = &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
	}
)

func isSyntheticModel(modelID string) bool {
	low := strings.ToLower(strings.TrimSpace(modelID))
	if low == "" {
		return false
	}
	return strings.HasPrefix(low, "syn:") || strings.HasPrefix(low, syntheticIDPrefix)
}

func syntheticAPIModelID(modelID string) string {
	id := strings.TrimSpace(modelID)
	low := strings.ToLower(id)
	syntheticMu.RLock()
	mapped := syntheticAPIIDs[low]
	syntheticMu.RUnlock()
	if mapped != "" {
		return mapped
	}
	if strings.HasPrefix(low, syntheticIDPrefix) {
		return id[len(syntheticIDPrefix):]
	}
	return id
}

func makeSyntheticInternalID(apiID string) string {
	apiID = strings.TrimSpace(apiID)
	low := strings.ToLower(apiID)
	if strings.HasPrefix(low, "syn:") || strings.HasPrefix(low, syntheticIDPrefix) {
		return apiID
	}
	return syntheticIDPrefix + apiID
}

func fetchSyntheticModels(apiKey string) ([]geminiModelItem, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("Synthetic API key missing")
	}
	return fetchSyntheticModelsFrom(syntheticModelsAPI, apiKey)
}

func fetchSyntheticModelsFrom(endpoint, apiKey string) ([]geminiModelItem, error) {
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "vaio-agent/"+normalizeVersion(appVersion))
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	res, err := syntheticHTTPCli.Do(req)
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
	return parseSyntheticModelsJSON(body)
}

func parseSyntheticModelsJSON(body []byte) ([]geminiModelItem, error) {
	var raw struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid models response")
	}
	var out []geminiModelItem
	seen := map[string]bool{}
	syntheticMu.Lock()
	for _, m := range raw.Data {
		apiID := strings.TrimSpace(m.ID)
		if apiID == "" {
			continue
		}
		lowAPI := strings.ToLower(apiID)
		// Skip pure embedding models
		if strings.Contains(lowAPI, "embedding") {
			continue
		}
		internalID := makeSyntheticInternalID(apiID)
		lowInternal := strings.ToLower(internalID)
		if seen[lowInternal] {
			continue
		}
		seen[lowInternal] = true
		syntheticAPIIDs[lowInternal] = apiID
		name := strings.TrimSpace(m.Name)
		if name == "" {
			name = apiID
		}
		out = append(out, geminiModelItem{ID: internalID, Name: name})
	}
	syntheticMu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out, nil
}
