package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestProvider(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	addr := "127.0.0.1:4567"
	origin := "http://" + addr
	key := "TEST_ONLY_SAMPLE_KEY"
	token := randomID()
	var lastMessages []message
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("missing key")
		}
		var req struct {
			Messages []message `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		lastMessages = req.Messages
		io.WriteString(w, `{"choices":[{"message":{"content":"yanıt"}}]}`)
	}))
	defer srv.Close()
	old := client
	defer func() { client = old }()
	client = srv.Client()
	h := webHandler(addr, token, config{URL: srv.URL, Model: "test"}, storeKey)
	post := func(data, auth, site string, want int) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", origin+"/agent", strings.NewReader(data))
		r.Header.Set("Authorization", "Bearer "+auth)
		r.Header.Set("Origin", site)
		h.ServeHTTP(w, r)
		if w.Code != want || strings.Contains(w.Body.String(), key) {
			t.Fatal(w.Code, "unexpected response")
		}
		return w.Body.String()
	}
	data := `{"action":"key","key":"TEST_ONLY_SAMPLE_KEY"}`
	post(data, "invalid", origin, 403)
	post(data, token, "https://example.org", 403)
	post(data, token, origin, 200)
	path, _ := keyPath()
	b, err := os.ReadFile(path)
	if err != nil || bytes.Contains(b, []byte(key)) || loadKey() != key {
		t.Fatal("DPAPI")
	}
	if !strings.Contains(post(`{"action":"chat","text":"merhaba","session":"test"}`, token, origin, 200), "yanıt") {
		t.Fatal("chat")
	}
	post(`{"action":"clear","session":"test"}`, token, origin, 200)
	if !strings.Contains(post(`{"action":"chat","text":"ikinci","session":"test"}`, token, origin, 200), "yanıt") {
		t.Fatal("chat after clear")
	}
	for _, m := range lastMessages {
		if strings.Contains(m.Content, "merhaba") {
			t.Fatal("cleared session leaked prior history")
		}
	}
	post(`{"action":"key","key":""}`, token, origin, 200)
	if loadKey() != "" {
		t.Fatal("delete")
	}
}
