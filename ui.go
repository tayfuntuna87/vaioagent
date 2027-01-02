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
	var progMu sync.Mutex
	liveProgress := ""
	setProgress := func(s string) {
		progMu.Lock()
		liveProgress = s
		progMu.Unlock()
	}
	getProgress := func() string {
		progMu.Lock()
		defer progMu.Unlock()
		return liveProgress
	}

	type request struct {
		Action, Key, Model, Text, Session, Profile, CWD string
		SkillName, SkillNewName, SkillDesc, SkillPrompt string
		Images                                          []string
		Disabled                                        []string
		Items                                           []json.RawMessage
		Tabs                                            []int
		Active                                          int
		MaxSteps                                        int
		Prefs                                           *uiPrefs
		Local                                           *customModel
		BaseURL                                         string
	}
	sessPath, _ := uiSessionsPath()
	prefsPath, _ := uiPrefsPath()
	disk := loadWebSessions(sessPath)
	prefs := loadUIPrefs(prefsPath)
	setCustomModels(prefs.CustomModels)
	if prefs.MaxSteps < 10 || prefs.MaxSteps > 200 {
		prefs.MaxSteps = defaultMaxSteps
	}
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
			http.Error(w, "Unauthorized", 403)
			return
		}
		var x request
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 12<<20)).Decode(&x) != nil {
			http.Error(w, "Invalid request.", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		answer := func(v any) { json.NewEncoder(w).Encode(v) }

		// Allow progress polling even while a chat turn holds mu.
		if x.Action == "progress" {
			answer(map[string]string{"text": getProgress()})
			return
		}

		if !mu.TryLock() {
			http.Error(w, "Agent is busy.", 409)
			return
		}
		defer mu.Unlock()

		switch x.Action {
		case "status":
			cwd, _ := os.Getwd()
			answer(map[string]any{"ready": c.Key != "", "synthetic_ready": c.SyntheticKey != "", "cwd": cwd, "model": c.Model, "version": appVersion, "max_steps": prefs.MaxSteps})
		case "prefs":
			answer(prefs)
		case "save_prefs":
			if x.Prefs != nil {
				p := *x.Prefs
				if p.Zoom < 75 || p.Zoom > 175 {
					p.Zoom = 100
				}
				if p.MaxSteps < 10 || p.MaxSteps > 200 {
					p.MaxSteps = defaultMaxSteps
				}
				p.CustomModels = prefs.CustomModels
				prefs = p
				if prefsPath != "" {
					_ = saveUIPrefs(prefsPath, prefs)
				}
			}
			answer(true)
		case "local_models":
			answer(map[string]any{"models": prefs.CustomModels})
		case "detect_local_model":
			models, normURL, err := fetchLocalServerModels(x.BaseURL, x.Key)
			if err != nil {
				http.Error(w, err.Error(), 502)
				return
			}
			answer(map[string]any{"models": models, "base_url": normURL})
		case "add_local_model":
			if x.Local == nil {
				http.Error(w, "Missing local model config.", 400)
				return
			}
			cm := *x.Local
			normURL, err := normalizeLocalBaseURL(cm.BaseURL)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			cm.BaseURL = normURL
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
			updated := false
			for i, ex := range prefs.CustomModels {
				if strings.EqualFold(ex.ModelID, cm.ModelID) {
					prefs.CustomModels[i] = cm
					updated = true
					break
				}
			}
			if !updated {
				prefs.CustomModels = append(prefs.CustomModels, cm)
			}
			setCustomModels(prefs.CustomModels)
			if prefsPath != "" {
				_ = saveUIPrefs(prefsPath, prefs)
			}
			answer(map[string]any{"model": cm, "models": prefs.CustomModels})
		case "del_local_model":
			id := strings.TrimSpace(x.Model)
			var next []customModel
			for _, ex := range prefs.CustomModels {
				if !strings.EqualFold(ex.ModelID, id) {
					next = append(next, ex)
				}
			}
			prefs.CustomModels = next
			setCustomModels(prefs.CustomModels)
			if prefsPath != "" {
				_ = saveUIPrefs(prefsPath, prefs)
			}
			answer(map[string]any{"models": prefs.CustomModels})
		case "set_cwd":
			dir := strings.TrimSpace(x.CWD)
			if dir == "" {
				http.Error(w, "Folder path is empty.", 400)
				return
			}
			if err := os.Chdir(dir); err != nil {
				http.Error(w, "Could not open folder: "+err.Error(), 400)
				return
			}
			cwd, _ := os.Getwd()
			answer(map[string]string{"cwd": cwd})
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
				http.Error(w, "Invalid API key format.", 400)
				return
			}
			if e := store(k); e != nil {
				http.Error(w, "Could not save key.", 500)
				return
			}
			c.Key = k
			answer(map[string]bool{"ready": k != ""})
		case "synthetic_key":
			k := strings.TrimSpace(x.Key)
			if k != "" && (len(k) > 4096 || strings.IndexFunc(k, func(r rune) bool { return r < 33 || r > 126 }) >= 0) {
				http.Error(w, "Invalid API key format.", 400)
				return
			}
			if e := storeSyntheticKey(k); e != nil {
				http.Error(w, "Could not save Synthetic key.", 500)
				return
			}
			c.SyntheticKey = k
			answer(map[string]bool{"synthetic_ready": k != ""})
		case "synthetic_models":
			list, err := fetchSyntheticModels(c.SyntheticKey)
			if err != nil {
				http.Error(w, "Synthetic models error: "+err.Error(), 502)
				return
			}
			answer(map[string]any{"models": list})
		case "skills":
			answer(map[string]any{"skills": allSkills()})
		case "save_skill":
			sk, err := saveUserSkill(x.SkillName, x.SkillDesc, x.SkillPrompt)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			answer(map[string]any{"skill": sk, "skills": allSkills()})
		case "del_skill":
			ok := deleteUserSkill(x.SkillName)
			answer(map[string]any{"ok": ok, "skills": allSkills()})
		case "rename_skill":
			sk, err := renameUserSkill(x.SkillName, x.SkillNewName)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			answer(map[string]any{"skill": sk, "skills": allSkills()})
		case "free_models":
			list, err := fetchOpenCodeFreeModels()
			if err != nil {
				http.Error(w, "Free models error: "+err.Error(), 502)
				return
			}
			answer(map[string]any{"models": list})
		case "clear":
			delete(histories, x.Session)
			persistDisk()
			answer(true)
		case "check_update":
			info, err := checkForUpdates()
			if err != nil {
				http.Error(w, "Update check failed: "+err.Error(), 502)
				return
			}
			answer(info)
		case "download_update":
			info, err := checkForUpdates()
			if err != nil {
				openPage(updateReleaseURL)
				answer(updateDownloadResult{URL: updateReleaseURL, Message: "Opened download page in browser."})
				return
			}
			res := downloadOrInstallUpdate(info)
			answer(res)
			if res.Restarting {
				go func() {
					time.Sleep(600 * time.Millisecond)
					os.Exit(0)
				}()
			}
		case "chat":
			if x.Session == "" || len(x.Session) > 80 || (strings.TrimSpace(x.Text) == "" && len(x.Images) == 0) {
				http.Error(w, "Message missing.", 400)
				return
			}
			userText := x.Text
			if exp, _, ok := expandSkillInput(userText); ok {
				userText = exp
			}
			if x.Model != "" {
				c.Model = x.Model
			}
			_, isLocal := findCustomModel(c.Model)
			if !isLocal && isSyntheticModel(c.Model) && c.SyntheticKey == "" {
				http.Error(w, "Synthetic API key missing.", 400)
				return
			}
			if !isLocal && !isSyntheticModel(c.Model) && !isFreeOpenCodeModel(c.Model) && c.Key == "" {
				http.Error(w, "Key or message missing.", 400)
				return
			}
			maxSteps := prefs.MaxSteps
			if x.MaxSteps >= 10 && x.MaxSteps <= 200 {
				maxSteps = x.MaxSteps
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
			setProgress("Working…")
			var liveLines []string
			next, e := turnWithLimit(c, append(h, message{Role: "user", Content: userText, Images: x.Images}), maxSteps, func(step int, desc string) {
				var joined string
				liveLines, joined = appendLiveLog(liveLines, fmt.Sprintf("#%d %s", step, desc), 5)
				setProgress(joined)
			})
			setProgress("")
			if e != nil {
				http.Error(w, e.Error()+" • Completed actions were not rolled back.", 502)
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
			answer(map[string]any{"reply": formatAssistantReply(next[len(next)-1]), "calls": calls})
		default:
			http.Error(w, "Unknown action", 404)
		}
	})
}

func serve(c config) {
	if cwd, err := os.Getwd(); err == nil && strings.EqualFold(cwd, filepath.Join(os.Getenv("SystemRoot"), "System32")) {
		exe, err := os.Executable()
		if err != nil || os.Chdir(filepath.Dir(exe)) != nil {
			fmt.Println("Could not open working directory.")
			return
		}
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		fmt.Println("Could not start local web UI:", e)
		return
	}
	token := randomID()
	addr := l.Addr().String()
	url := "http://" + addr + "/#" + token
	fmt.Println("Full access • Commands and file writes run without confirmation.\nDo not share this private link. Press Ctrl+C to exit.\n", url)
	server := http.Server{Handler: webHandler(addr, token, c, storeKey), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second}
	go openPage(url)
	fmt.Println(server.Serve(l))
}
