package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	defaultAgents  = []string{"General Assistant", "Code Expert", "Analyst", "Planner"}
	defaultAgentDs = []string{"All tasks", "Code and tests", "Project review", "Plan only"}
	defaultTools   = []string{"list_dir", "read_file", "write_file", "run_shell"}
	defaultToolDs  = []string{"List folder entries", "Read UTF-8 file", "Write UTF-8 file", "Run shell command"}
	defaultPresets = []string{
		"Inspect the project structure and summarize the key files.",
		"Run the tests and identify the root cause of any failure.",
		"Write a simple function that adds two numbers in Go.",
	}
	defaultPresetTitles = []string{"Inspect project", "Debug issue", "Write code"}
)

type uiMsg struct {
	User     string   `json:"user"`
	Agent    string   `json:"agent"`
	Provider string   `json:"provider,omitempty"`
	Reply    string   `json:"reply"`
	Calls    []string `json:"calls,omitempty"`
	Err      bool     `json:"err,omitempty"`
}

type uiSession struct {
	SID     string    `json:"sid"`
	Name    string    `json:"name"`
	Log     []uiMsg   `json:"log"`
	History []message `json:"history,omitempty"`
	Steps   int       `json:"steps"`
	Draft   string    `json:"draft"`
	Agent   int       `json:"agent"`
	Model   int       `json:"model"`
}

type uiSessionsFile struct {
	Items  []*uiSession `json:"items"`
	Tabs   []int        `json:"tabs"`
	Active int          `json:"active"`
}

type uiJob struct {
	Text string `json:"text"`
	Time string `json:"time"`
}

type uiPrefs struct {
	Zoom         int           `json:"zoom"`
	Sidebar      bool          `json:"sidebar"`
	MaxSteps     int           `json:"max_steps,omitempty"`
	Model        string        `json:"model,omitempty"`
	Memory       string        `json:"memory,omitempty"`
	Disabled     []string      `json:"disabled,omitempty"`
	Jobs         []uiJob       `json:"jobs,omitempty"`
	Lang         string        `json:"lang,omitempty"`
	CustomModels []customModel `json:"custom_models,omitempty"`
}

type uiState struct {
	Items        []*uiSession
	Tabs         []int
	Active       int
	Models       []string
	ModelIDs     []string
	CustomModels []customModel
	Disabled     map[string]bool
	Memory       string
	Jobs         []uiJob
	Zoom         int
	MaxSteps     int
	Sidebar      bool
	CWD          string
	Ready          bool
	GeminiReady    bool
	SyntheticReady bool
	Working        bool
	Status       string
	Lang         string
}

func newSessionID() string {
	return randomID()[:16]
}

func newEmptySession(modelIdx int) *uiSession {
	return &uiSession{
		SID:   newSessionID(),
		Name:  "New session",
		Model: modelIdx,
	}
}

func defaultUIPrefs() uiPrefs {
	return uiPrefs{
		Zoom:     100,
		Sidebar:  true,
		MaxSteps: defaultMaxSteps,
	}
}

func uiPrefsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "VaioAgent", "ui_settings.json"), nil
}

func uiSessionsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "VaioAgent", "sessions.json"), nil
}

func saveSessions(path string, st *uiState) error {
	if path == "" || st == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	payload := uiSessionsFile{
		Items:  st.Items,
		Tabs:   st.Tabs,
		Active: st.Active,
	}
	b, err := json.Marshal(payload)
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

func loadSessions(path string, st *uiState) bool {
	if path == "" || st == nil {
		return false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var payload uiSessionsFile
	if json.Unmarshal(b, &payload) != nil || len(payload.Items) == 0 {
		return false
	}
	var valid []*uiSession
	for _, s := range payload.Items {
		if s == nil {
			continue
		}
		if s.SID == "" {
			s.SID = newSessionID()
		}
		if s.Name == "" {
			s.Name = "New session"
		}
		if s.Agent < 0 || s.Agent >= len(defaultAgents) {
			s.Agent = 0
		}
		if s.Model < 0 || s.Model >= len(st.ModelIDs) {
			s.Model = 0
		}
		valid = append(valid, s)
	}
	if len(valid) == 0 {
		return false
	}
	st.Items = valid
	var tabs []int
	seen := map[int]bool{}
	for _, t := range payload.Tabs {
		if t >= 0 && t < len(valid) && !seen[t] {
			tabs = append(tabs, t)
			seen[t] = true
		}
	}
	if len(tabs) == 0 {
		tabs = []int{0}
	}
	st.Tabs = tabs
	if payload.Active >= 0 && payload.Active < len(valid) {
		st.Active = payload.Active
	} else {
		st.Active = tabs[0]
	}
	if !seen[st.Active] {
		st.Tabs = append(st.Tabs, st.Active)
	}
	return true
}

func loadUIPrefs(path string) uiPrefs {
	p := defaultUIPrefs()
	b, err := os.ReadFile(path)
	if err != nil {
		return p
	}
	if json.Unmarshal(b, &p) != nil {
		return defaultUIPrefs()
	}
	if p.Zoom < 75 || p.Zoom > 175 {
		p.Zoom = 100
	}
	if p.MaxSteps < 10 || p.MaxSteps > 200 {
		p.MaxSteps = defaultMaxSteps
	}
	return p
}

func saveUIPrefs(path string, p uiPrefs) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func newUIState(cwd, model string, prefs uiPrefs) *uiState {
	var models []string
	var ids []string
	setCustomModels(prefs.CustomModels)
	// Always place user-defined local/custom models FIRST so they are never pushed off-screen.
	for _, cm := range prefs.CustomModels {
		id := strings.TrimSpace(cm.ModelID)
		if id == "" {
			continue
		}
		name := strings.TrimSpace(cm.Name)
		if name == "" {
			name = id
		}
		models = append(models, name)
		ids = append(ids, id)
	}
	builtInNames := []string{"Kimi K3", "DeepSeek V4.1 Flash", "GLM 5.3", "Qwen 3.8 Max"}
	builtInIDs := []string{"kimi-k3", "deepseek-v4.1-flash", "glm-5.3", "qwen3.8-max"}
	for i, bid := range builtInIDs {
		dup := false
		for _, existing := range ids {
			if strings.EqualFold(existing, bid) {
				dup = true
				break
			}
		}
		if !dup {
			models = append(models, builtInNames[i])
			ids = append(ids, bid)
		}
	}
	if prefs.Model != "" {
		model = prefs.Model
	}
	if model == "" {
		model = "deepseek-v4.1-flash"
	}
	idx := -1
	for i, id := range ids {
		if id == model {
			idx = i
			break
		}
	}
	if idx < 0 {
		models = append(models, model)
		ids = append(ids, model)
		idx = len(ids) - 1
	}
	dis := map[string]bool{}
	for _, t := range prefs.Disabled {
		dis[t] = true
	}
	zoom := prefs.Zoom
	if zoom < 75 || zoom > 175 {
		zoom = 100
	}
	maxSteps := prefs.MaxSteps
	if maxSteps < 10 || maxSteps > 200 {
		maxSteps = defaultMaxSteps
	}
	s := newEmptySession(idx)
	return &uiState{
		Items:        []*uiSession{s},
		Tabs:         []int{0},
		Active:       0,
		Models:       models,
		ModelIDs:     ids,
		CustomModels: append([]customModel(nil), prefs.CustomModels...),
		Disabled:     dis,
		Memory:       prefs.Memory,
		Jobs:         append([]uiJob(nil), prefs.Jobs...),
		Zoom:         zoom,
		MaxSteps:     maxSteps,
		Sidebar:      prefs.Sidebar,
		CWD:          cwd,
	}
}

func (st *uiState) prefs() uiPrefs {
	var dis []string
	for _, t := range defaultTools {
		if st.Disabled[t] {
			dis = append(dis, t)
		}
	}
	model := ""
	if cur := st.current(); cur != nil && cur.Model >= 0 && cur.Model < len(st.ModelIDs) {
		model = st.ModelIDs[cur.Model]
	}
	return uiPrefs{
		Zoom:         st.Zoom,
		Sidebar:      st.Sidebar,
		MaxSteps:     st.MaxSteps,
		Model:        model,
		Memory:       st.Memory,
		Disabled:     dis,
		Jobs:         append([]uiJob(nil), st.Jobs...),
		Lang:         curLang,
		CustomModels: append([]customModel(nil), st.CustomModels...),
	}
}

func (st *uiState) current() *uiSession {
	if len(st.Items) == 0 {
		s := newEmptySession(0)
		st.Items = []*uiSession{s}
		st.Tabs = []int{0}
		st.Active = 0
	}
	if st.Active < 0 || st.Active >= len(st.Items) {
		st.Active = 0
	}
	return st.Items[st.Active]
}

func (st *uiState) ensureModel(id string) int {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0
	}
	for i, existing := range st.ModelIDs {
		if strings.EqualFold(existing, id) {
			return i
		}
	}
	st.Models = append(st.Models, id)
	st.ModelIDs = append(st.ModelIDs, id)
	return len(st.ModelIDs) - 1
}

func (st *uiState) mergeGeminiModels(list []geminiModelItem) int {
	added := 0
	for _, gm := range list {
		id := strings.TrimSpace(gm.ID)
		if id == "" {
			continue
		}
		found := false
		for i, existing := range st.ModelIDs {
			if strings.EqualFold(existing, id) {
				if gm.Name != "" {
					st.Models[i] = gm.Name
				}
				found = true
				break
			}
		}
		if !found {
			name := gm.Name
			if name == "" {
				name = id
			}
			st.Models = append(st.Models, name)
			st.ModelIDs = append(st.ModelIDs, id)
			added++
		}
	}
	return added
}

func (st *uiState) addCustomModel(cm customModel) (int, error) {
	normURL, err := normalizeLocalBaseURL(cm.BaseURL)
	if err != nil {
		return -1, err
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
	for i, existing := range st.CustomModels {
		if strings.EqualFold(existing.ModelID, cm.ModelID) {
			st.CustomModels[i] = cm
			updated = true
			break
		}
	}
	if !updated {
		st.CustomModels = append(st.CustomModels, cm)
	}
	setCustomModels(st.CustomModels)
	for i, id := range st.ModelIDs {
		if strings.EqualFold(id, cm.ModelID) {
			st.Models[i] = cm.Name
			st.ModelIDs[i] = cm.ModelID
			return i, nil
		}
	}
	st.Models = append(st.Models, cm.Name)
	st.ModelIDs = append(st.ModelIDs, cm.ModelID)
	return len(st.ModelIDs) - 1, nil
}

func (st *uiState) removeCustomModel(modelID string) bool {
	id := strings.TrimSpace(modelID)
	idx := -1
	for i, cm := range st.CustomModels {
		if strings.EqualFold(cm.ModelID, id) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	st.CustomModels = append(st.CustomModels[:idx], st.CustomModels[idx+1:]...)
	setCustomModels(st.CustomModels)
	for i, mid := range st.ModelIDs {
		if strings.EqualFold(mid, id) {
			st.ModelIDs = append(st.ModelIDs[:i], st.ModelIDs[i+1:]...)
			st.Models = append(st.Models[:i], st.Models[i+1:]...)
			for _, sess := range st.Items {
				if sess.Model == i {
					sess.Model = 0
				} else if sess.Model > i {
					sess.Model--
				}
			}
			break
		}
	}
	return true
}

func (st *uiState) activeModelID() string {
	cur := st.current()
	if cur != nil && cur.Model >= 0 && cur.Model < len(st.ModelIDs) {
		return st.ModelIDs[cur.Model]
	}
	return ""
}

func modelProviderLabel(id string) string {
	if _, ok := findCustomModel(id); ok {
		return "Local LLM"
	}
	if isSyntheticModel(id) {
		return "Synthetic"
	}
	if isGeminiModel(id) {
		return "Gemini"
	}
	if isFreeOpenCodeModel(id) {
		return "OpenCode Free"
	}
	return "OpenCode Go"
}

func (st *uiState) activeProviderName() string {
	return modelProviderLabel(st.activeModelID())
}

func (st *uiState) activeProviderReady() bool {
	id := st.activeModelID()
	if _, ok := findCustomModel(id); ok {
		return true
	}
	if isSyntheticModel(id) {
		return st.SyntheticReady
	}
	if isGeminiModel(id) {
		return st.GeminiReady
	}
	if isFreeOpenCodeModel(id) {
		return true
	}
	return st.Ready
}

func (st *uiState) anyProviderReady() bool {
	return st.Ready || st.GeminiReady || st.SyntheticReady || len(st.CustomModels) > 0
}

func (st *uiState) fresh() {
	m := 0
	if cur := st.current(); cur != nil {
		m = cur.Model
	}
	st.Items = append(st.Items, newEmptySession(m))
	idx := len(st.Items) - 1
	st.Tabs = append(st.Tabs, idx)
	st.Active = idx
}

func (st *uiState) selectTab(i int) {
	if i < 0 || i >= len(st.Items) {
		return
	}
	st.Active = i
	for _, t := range st.Tabs {
		if t == i {
			return
		}
	}
	st.Tabs = append(st.Tabs, i)
}

func (st *uiState) closeTab(i int) {
	var next []int
	for _, t := range st.Tabs {
		if t != i {
			next = append(next, t)
		}
	}
	st.Tabs = next
	if len(st.Tabs) == 0 {
		st.fresh()
		return
	}
	if st.Active == i {
		st.Active = st.Tabs[len(st.Tabs)-1]
	}
}

func (st *uiState) deleteSession(i int) {
	if i < 0 || i >= len(st.Items) {
		return
	}
	st.Items = append(st.Items[:i], st.Items[i+1:]...)
	var tabs []int
	for _, n := range st.Tabs {
		if n == i {
			continue
		}
		if n > i {
			n--
		}
		tabs = append(tabs, n)
	}
	st.Tabs = tabs
	if len(st.Items) == 0 {
		st.Items = []*uiSession{newEmptySession(0)}
		st.Tabs = []int{0}
		st.Active = 0
		return
	}
	if st.Active == i {
		if len(st.Tabs) > 0 {
			st.Active = st.Tabs[0]
		} else {
			st.Active = 0
		}
	} else if st.Active > i {
		st.Active--
	}
	found := false
	for _, n := range st.Tabs {
		if n == st.Active {
			found = true
			break
		}
	}
	if !found {
		st.Tabs = append(st.Tabs, st.Active)
	}
}

func (st *uiState) clearSession(i int) {
	if i < 0 || i >= len(st.Items) {
		return
	}
	s := st.Items[i]
	s.SID = newSessionID()
	s.Name = "New session"
	s.Log = nil
	s.History = nil
	s.Steps = 0
}

func (st *uiState) renameSession(i int, name string) {
	if i < 0 || i >= len(st.Items) {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	st.Items[i].Name = name
}

func (st *uiState) filterSessions(query string) []int {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []int
	for i := len(st.Items) - 1; i >= 0; i-- {
		s := st.Items[i]
		if len(s.Log) == 0 {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(s.Name), q) {
			out = append(out, i)
		}
	}
	return out
}

func (st *uiState) toggleTool(name string) {
	if st.Disabled == nil {
		st.Disabled = map[string]bool{}
	}
	if st.Disabled[name] {
		delete(st.Disabled, name)
	} else {
		st.Disabled[name] = true
	}
}

func (st *uiState) setZoom(z int) int {
	if z < 75 {
		z = 75
	}
	if z > 175 {
		z = 175
	}
	st.Zoom = z
	return z
}

func (st *uiState) scale(px int) int {
	v := (px*st.Zoom + 50) / 100
	if v < 1 && px > 0 {
		return 1
	}
	return v
}

func (st *uiState) exportMarkdown(i int) string {
	if i < 0 || i >= len(st.Items) {
		return ""
	}
	var b strings.Builder
	for _, m := range st.Items[i].Log {
		b.WriteString("## You\n\n")
		b.WriteString(m.User)
		b.WriteString("\n\n## Vaio\n\n")
		if len(m.Calls) > 0 {
			b.WriteString("_Tools: ")
			b.WriteString(strings.Join(m.Calls, " → "))
			b.WriteString("_\n\n")
		}
		b.WriteString(m.Reply)
		b.WriteString("\n\n")
	}
	return b.String()
}

func (st *uiState) exportJSON(i int) ([]byte, error) {
	if i < 0 || i >= len(st.Items) {
		return nil, os.ErrInvalid
	}
	return json.MarshalIndent(st.Items[i].Log, "", "  ")
}

func sessionTitleFromPrompt(prompt string) string {
	p := strings.TrimSpace(strings.ReplaceAll(prompt, "\n", " "))
	r := []rune(p)
	if len(r) > 42 {
		return string(r[:42])
	}
	if len(r) == 0 {
		return "New session"
	}
	return p
}

func defaultExportName(md bool) string {
	ext := ".json"
	if md {
		ext = ".md"
	}
	return "vaio-" + time.Now().Format("20060102-150405") + ext
}
