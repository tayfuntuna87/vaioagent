package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type customModel struct {
	Name    string `json:"name"`
	ModelID string `json:"model_id"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key,omitempty"`
}

var (
	customModelsMu sync.RWMutex
	customModels   []customModel
	localClient    = &http.Client{
		Timeout: 300 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	localProbeClient = &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
	}
)

// normalizeLocalBaseURL turns inputs like "127.0.0.1:1235" or "http://192.168.1.5:11434"
// into a clean OpenAI-compatible base URL ending in "/v1" (or preserves explicit custom path).
func normalizeLocalBaseURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("server address is required")
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("invalid server URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("only http:// or https:// is supported")
	}
	if u.Hostname() == "" {
		return "", fmt.Errorf("missing host or IP address")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("remove credentials, query, or fragment from URL")
	}
	p := strings.TrimRight(u.Path, "/")
	if p == "" {
		p = "/v1"
	}
	u.Path = p
	return strings.TrimRight(u.String(), "/"), nil
}

func setCustomModels(list []customModel) {
	cp := make([]customModel, 0, len(list))
	for _, cm := range list {
		norm, err := normalizeLocalBaseURL(cm.BaseURL)
		if err != nil {
			continue
		}
		cm.BaseURL = norm
		cm.Name = strings.TrimSpace(cm.Name)
		cm.ModelID = strings.TrimSpace(cm.ModelID)
		cm.APIKey = strings.TrimSpace(cm.APIKey)
		if cm.ModelID == "" {
			if cm.Name != "" {
				cm.ModelID = sanitizeLocalModelID(cm.Name)
			} else {
				cm.ModelID = "local-model"
			}
		}
		if cm.Name == "" {
			cm.Name = cm.ModelID
		}
		cp = append(cp, cm)
	}
	customModelsMu.Lock()
	customModels = cp
	customModelsMu.Unlock()
}

func sanitizeLocalModelID(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-_.")
	if out == "" {
		return "local-model"
	}
	return out
}

func findCustomModel(modelID string) (customModel, bool) {
	id := strings.TrimSpace(modelID)
	if id == "" {
		return customModel{}, false
	}
	customModelsMu.RLock()
	defer customModelsMu.RUnlock()
	for _, cm := range customModels {
		if strings.EqualFold(cm.ModelID, id) {
			return cm, true
		}
	}
	return customModel{}, false
}

func fetchLocalServerModels(rawURL, apiKey string) ([]string, string, error) {
	baseURL, err := normalizeLocalBaseURL(rawURL)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequest("GET", baseURL+"/models", nil)
	if err != nil {
		return nil, baseURL, err
	}
	req.Header.Set("User-Agent", "vaio-agent/"+normalizeVersion(appVersion))
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = "local"
	}
	req.Header.Set("Authorization", "Bearer "+key)
	res, err := localProbeClient.Do(req)
	if err != nil {
		return nil, baseURL, fmt.Errorf("cannot reach %s: %w", baseURL, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, baseURL, fmt.Errorf("HTTP %d from %s/models", res.StatusCode, baseURL)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return nil, baseURL, err
	}
	var raw struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, baseURL, fmt.Errorf("invalid /models response")
	}
	var out []string
	seen := map[string]bool{}
	for _, item := range raw.Data {
		id := strings.TrimSpace(item.ID)
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, baseURL, nil
}

// formatAssistantReply preserves reasoning cleanly (either reasoning_content or <think>...</think>)
// as a concise blockquote above the final answer so it renders nicely across all 3 UI targets.
func formatAssistantReply(m message) string {
	reason := strings.TrimSpace(m.Reason)
	content := strings.TrimSpace(m.Content)

	// Extract inline <think>...</think> emitted by some local reasoning servers.
	if reason == "" && strings.Contains(content, "<think>") {
		if start := strings.Index(content, "<think>"); start >= 0 {
			rest := content[start+len("<think>"):]
			if end := strings.Index(rest, "</think>"); end >= 0 {
				reason = strings.TrimSpace(rest[:end])
				content = strings.TrimSpace(content[:start] + rest[end+len("</think>"):])
			}
		}
	}

	if reason == "" {
		return m.Content
	}
	var b strings.Builder
	b.WriteString("> **Reasoning**\n")
	for _, line := range strings.Split(strings.ReplaceAll(reason, "\r\n", "\n"), "\n") {
		b.WriteString("> ")
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if content != "" {
		b.WriteByte('\n')
		b.WriteString(content)
	}
	return b.String()
}
