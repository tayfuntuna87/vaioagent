package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestAgent(t *testing.T) {
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(t.TempDir())
	os.WriteFile("test.txt", []byte("örnek"), 0600)
	old := client
	defer func() { client = old }()
	i := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []message
			Tools    []any
		}
		if r.Header.Get("x-opencode-session") == "" || r.UserAgent() != "vaio-agent/1.0" {
			t.Error("missing routing headers")
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Tools) != 5 || r.Header.Get("Authorization") != "Bearer test" || r.URL.Path != "/chat/completions" {
			t.Error("request")
		}
		i++
		if i == 1 {
			m := message{Role: "assistant"}
			for j, v := range [][]string{{"read_file", `{"path":"test.txt"}`}, {"run_shell", `{"command":"echo VAIO"}`}, {"write_file", `{"path":"test.txt","content":"X"}`}} {
				a := call{ID: fmt.Sprint(j), Type: "function"}
				a.Function.Name = v[0]
				a.Function.Arguments = v[1]
				m.Calls = append(m.Calls, a)
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": m}}})
			return
		}
		if i == 3 {
			w.WriteHeader(401)
			return
		}
		for j, expected := range []string{"örnek", "VAIO", "Kaydedildi"} {
			if len(req.Messages) < 4 || !strings.Contains(req.Messages[j+1].Content, expected) || req.Messages[j+1].ID != fmt.Sprint(j) {
				t.Error("tool", j)
			}
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"OK"}}]}`)
	}))
	defer server.Close()
	client = server.Client()
	c := config{Key: "test", URL: server.URL, Model: "model"}
	h, e := turn(c, nil)
	if e != nil || len(h) != 5 {
		t.Fatal(e, h)
	}
	if _, e = complete(c, h); e == nil || !strings.Contains(e.Error(), "401") {
		t.Error(e)
	}
	b, _ := os.ReadFile("test.txt")
	if string(b) != "X" {
		t.Fatal("unattended write failed")
	}
}
func TestLimits(t *testing.T) {
	if len([]rune(limit(strings.Repeat("ş", 10000)))) > 8000 {
		t.Fatal("limit")
	}
}

func TestAbsoluteFileAccess(t *testing.T) {
	dir := t.TempDir()
	path := dir + string(os.PathSeparator) + "outside.txt"
	data, _ := json.Marshal(map[string]string{"path": path, "content": "test"})
	a := call{}
	a.Function.Name = "write_file"
	a.Function.Arguments = string(data)
	if _, err := run(a); err != nil {
		t.Fatal(err)
	}
	data, _ = json.Marshal(map[string]string{"path": path})
	a.Function.Name = "read_file"
	a.Function.Arguments = string(data)
	result, err := run(a)
	if err != nil || result != "test" {
		t.Fatal(result, err)
	}
	data, _ = json.Marshal(map[string]string{"path": dir})
	a.Function.Name = "list_dir"
	a.Function.Arguments = string(data)
	result, err = run(a)
	if err != nil || !strings.Contains(result, "outside.txt") {
		t.Fatal(result, err)
	}
}

func TestCompleteOmitsEmptyTools(t *testing.T) {
	oldDisabled := disabled
	disabled = map[string]bool{"read_file": true, "list_dir": true, "write_file": true, "run_shell": true, "save_skill": true}
	defer func() { disabled = oldDisabled }()
	oldClient := client
	defer func() { client = oldClient }()
	var raw map[string]any
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Error(err)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"OK"}}]}`)
	}))
	defer srv.Close()
	client = srv.Client()
	_, err := complete(config{Key: "test", URL: srv.URL, Model: "model"}, []message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := raw["tools"]; exists {
		t.Fatalf("expected tools to be omitted when all disabled, got %#v", raw["tools"])
	}
}

func TestTurnStepLimitGracefulSummary(t *testing.T) {
	oldClient := client
	defer func() { client = oldClient }()
	calls := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		calls++
		if calls == 1 {
			m := message{Role: "assistant"}
			a := call{ID: "1", Type: "function"}
			a.Function.Name = "list_dir"
			a.Function.Arguments = `{"path":"."}`
			m.Calls = append(m.Calls, a)
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": m}}})
			return
		}
		if calls == 2 {
			// Exceeds limit (maxSteps=1) -> should trigger summary without tools.
			m := message{Role: "assistant"}
			a := call{ID: "2", Type: "function"}
			a.Function.Name = "list_dir"
			a.Function.Arguments = `{"path":"."}`
			m.Calls = append(m.Calls, a)
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": m}}})
			return
		}
		if _, hasTools := req["tools"]; hasTools {
			t.Error("expected summary request to omit tools")
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Özet rapor hazır"}}]}`)
	}))
	defer srv.Close()
	client = srv.Client()
	h, err := turnWithLimit(config{Key: "test", URL: srv.URL, Model: "model"}, []message{{Role: "user", Content: "incele"}}, 1, nil)
	if err != nil {
		t.Fatalf("expected graceful summary instead of error, got: %v", err)
	}
	if len(h) == 0 || !strings.Contains(h[len(h)-1].Content, "Özet rapor") {
		t.Fatalf("unexpected final history: %+v", h)
	}
}
