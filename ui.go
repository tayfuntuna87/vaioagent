package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed Vaio.html
var page []byte

func randomID() string {
	var b [32]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b[:])
}
type webSessionsStore struct {
	Items     []json.RawMessage    `json:"items,omitempty"`
	Tabs      []int                `json:"tabs,omitempty"`
	Active    int                  `json:"active"`
	Histories map[string][]message `json:"histories,omitempty"`
}

func loadWebSessions(path string) webSessionsStore {
	st := webSessionsStore{Histories: map[string][]message{}}
	if path == "" {
		return st
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	_ = json.Unmarshal(b, &st)
	if st.Histories == nil {
		st.Histories = map[string][]message{}
	}
	return st
}

func saveWebSessions(path string, st webSessionsStore) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	_ = os.Remove(path)
	return os.Rename(tmp, path)
}

func webHandler(addr, token string, c config, store func(string) error) http.Handler {
	var mu sync.Mutex
	type request struct {
		Action, Key, Model, Text, Session, Profile string
		Disabled                                   []string
		Items                                      []json.RawMessage
		Tabs                                       []int
		Active                                     int
	}
	sessPath, _ := uiSessionsPath()
	disk := loadWebSessions(sessPath)
	histories := disk.Histories
	persistDisk := func() {
		disk.Histories = histories
		_ = saveWebSessions(sessPath, disk)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != addr {
			http.Error(w, "host", 403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/agent" || r.Header.Get("Origin") != "http://"+addr || r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "Yetkisiz", 403)
			return
		}
		if !mu.TryLock() {
			http.Error(w, "Ajan meşgul.", 409)
			return
		}
		defer mu.Unlock()
		var x request
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&x) != nil {
			http.Error(w, "İstek okunamadı.", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		answer := func(v any) { json.NewEncoder(w).Encode(v) }
		switch x.Action {
		case "status":
			cwd, _ := os.Getwd()
			answer(map[string]any{"ready": c.Key != "", "cwd": cwd, "model": c.Model})
		case "sessions":
			answer(map[string]any{"items": disk.Items, "tabs": disk.Tabs, "active": disk.Active})
		case "save_sessions":
			disk.Items = x.Items
			disk.Tabs = x.Tabs
			disk.Active = x.Active
			persistDisk()
			answer(true)
		case "key":
			k := strings.TrimSpace(x.Key)
			if k != "" && (len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0) {
				http.Error(w, "Geçersiz anahtar biçimi.", 400)
				return
			}
			if e := store(k); e != nil {
				http.Error(w, "Anahtar kaydedilemedi.", 500)
				return
			}
			c.Key = k
			answer(map[string]bool{"ready": k != ""})
		case "clear":
			delete(histories, x.Session)
			persistDisk()
			answer(true)
		case "chat":
			if c.Key == "" || x.Session == "" || len(x.Session) > 80 || strings.TrimSpace(x.Text) == "" {
				http.Error(w, "Anahtar veya mesaj eksik.", 400)
				return
			}
			if x.Model != "" {
				c.Model = x.Model
			}
			h := histories[x.Session]
			if len(h) == 0 {
				h = []message{{Role: "system", Content: instructions + " " + x.Profile}}
			}
			sessionID = "vaio-" + x.Session
			disabled = map[string]bool{}
			for _, v := range x.Disabled {
				disabled[v] = true
			}
			next, e := turn(c, append(h, message{Role: "user", Content: x.Text}))
			if e != nil {
				http.Error(w, e.Error()+" • Tamamlanan işlemler geri alınmadı.", 502)
				return
			}
			histories[x.Session] = next
			persistDisk()
			calls := []string{}
			for _, m := range next[len(h):] {
				for _, a := range m.Calls {
					calls = append(calls, a.Function.Name)
				}
			}
			answer(map[string]any{"reply": next[len(next)-1].Content, "calls": calls})
		default:
			http.Error(w, "İşlem bulunamadı", 404)
		}
	})
}
func serve(c config) {
	if cwd, err := os.Getwd(); err == nil && strings.EqualFold(cwd, filepath.Join(os.Getenv("SystemRoot"), "System32")) {
		exe, err := os.Executable()
		if err != nil || os.Chdir(filepath.Dir(exe)) != nil {
			fmt.Println("Çalışma klasörü açılamadı.")
			return
		}
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		fmt.Println("Yerel arayüz açılamadı.", e)
		return
	}
	token := randomID()
	addr := l.Addr().String()
	url := "http://" + addr + "/#" + token
	fmt.Println("Tam yetki • Komutlar ve dosya yazma işlemleri onaysız çalışır.\nBu özel bağlantıyı paylaşmayın. Çıkış için Ctrl+C.\n", url)
	server := http.Server{Handler: webHandler(addr, token, c, storeKey), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	go openPage(url)
	fmt.Println(server.Serve(l))
}
