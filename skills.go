package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Builtin     bool   `json:"builtin,omitempty"`
}

var (
	skillsMu   sync.Mutex
	userSkills []Skill
	skillsInit bool
)

func builtinSkills() []Skill {
	return []Skill{
		{
			Name:        "goal",
			Description: "Thorough mode — do not stop until the goal is fully achieved and verified",
			Prompt:      "GOAL MODE: Be extra thorough and do not stop until the entire goal is completely achieved and verified. Check edge cases, test your changes, and report the final verified result clearly.",
			Builtin:     true,
		},
		{
			Name:        "learn",
			Description: "Teach Vaio a new /skill (usage: /learn name instructions)",
			Prompt:      "",
			Builtin:     true,
		},
		{
			Name:        "skills",
			Description: "List all built-in and learned skills",
			Prompt:      "",
			Builtin:     true,
		},
		{
			Name:        "model",
			Description: "Switch model",
			Prompt:      "",
			Builtin:     true,
		},
		{
			Name:        "clear",
			Description: "Clear current session",
			Prompt:      "",
			Builtin:     true,
		},
		{
			Name:        "save",
			Description: "Export session to Markdown/JSON",
			Prompt:      "",
			Builtin:     true,
		},
		{
			Name:        "auto",
			Description: "Full access mode info",
			Prompt:      "",
			Builtin:     true,
		},
		{
			Name:        "exit",
			Description: "Close tab",
			Prompt:      "",
			Builtin:     true,
		},
	}
}

func normalizeSkillName(name string) string {
	s := strings.TrimSpace(name)
	s = strings.TrimPrefix(s, "/")
	s = strings.Join(strings.Fields(s), "-")
	return strings.ToLower(s)
}

func skillsFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "VaioAgent", "skills.json"), nil
}

func loadSkillsLocked() {
	if skillsInit {
		return
	}
	skillsInit = true
	p, err := skillsFilePath()
	if err != nil {
		return
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var list []Skill
	if json.Unmarshal(b, &list) == nil {
		for i := range list {
			list[i].Name = normalizeSkillName(list[i].Name)
			list[i].Builtin = false
		}
		userSkills = list
	}
}

func persistSkillsLocked() error {
	p, err := skillsFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(userSkills, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	_ = os.Remove(p)
	return os.Rename(tmp, p)
}

func allSkills() []Skill {
	skillsMu.Lock()
	defer skillsMu.Unlock()
	loadSkillsLocked()
	out := builtinSkills()
	out = append(out, userSkills...)
	return out
}

func userSkillsList() []Skill {
	skillsMu.Lock()
	defer skillsMu.Unlock()
	loadSkillsLocked()
	out := make([]Skill, len(userSkills))
	copy(out, userSkills)
	return out
}

func saveUserSkill(name, desc, prompt string) (Skill, error) {
	n := normalizeSkillName(name)
	if n == "" {
		return Skill{}, fmt.Errorf("skill name is required")
	}
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return Skill{}, fmt.Errorf("skill instructions are required")
	}
	desc = strings.TrimSpace(desc)
	if desc == "" {
		desc = prompt
		if len([]rune(desc)) > 64 {
			desc = string([]rune(desc)[:64]) + "…"
		}
	}
	sk := Skill{Name: n, Description: desc, Prompt: prompt}
	skillsMu.Lock()
	defer skillsMu.Unlock()
	loadSkillsLocked()
	updated := false
	for i, ex := range userSkills {
		if ex.Name == n {
			userSkills[i] = sk
			updated = true
			break
		}
	}
	if !updated {
		userSkills = append(userSkills, sk)
	}
	if err := persistSkillsLocked(); err != nil {
		return Skill{}, err
	}
	return sk, nil
}

func deleteUserSkill(name string) bool {
	n := normalizeSkillName(name)
	skillsMu.Lock()
	defer skillsMu.Unlock()
	loadSkillsLocked()
	for i, ex := range userSkills {
		if ex.Name == n {
			userSkills = append(userSkills[:i], userSkills[i+1:]...)
			_ = persistSkillsLocked()
			return true
		}
	}
	return false
}

func renameUserSkill(oldName, newName string) (Skill, error) {
	oldN := normalizeSkillName(oldName)
	newN := normalizeSkillName(newName)
	if oldN == "" || newN == "" {
		return Skill{}, fmt.Errorf("skill name is required")
	}
	for _, b := range builtinSkills() {
		if b.Name == newN {
			return Skill{}, fmt.Errorf("/%s is a built-in command", newN)
		}
	}
	skillsMu.Lock()
	defer skillsMu.Unlock()
	loadSkillsLocked()
	idx := -1
	for i, ex := range userSkills {
		if ex.Name == oldN {
			idx = i
		} else if ex.Name == newN {
			return Skill{}, fmt.Errorf("skill /%s already exists", newN)
		}
	}
	if idx < 0 {
		return Skill{}, fmt.Errorf("skill /%s not found", oldN)
	}
	userSkills[idx].Name = newN
	if err := persistSkillsLocked(); err != nil {
		return Skill{}, err
	}
	return userSkills[idx], nil
}

func filterSkills(prefix string) []Skill {
	p := normalizeSkillName(prefix)
	all := allSkills()
	if p == "" {
		return all
	}
	var out []Skill
	for _, s := range all {
		if strings.HasPrefix(s.Name, p) || strings.Contains(s.Name, p) || strings.Contains(strings.ToLower(s.Description), p) {
			out = append(out, s)
		}
	}
	return out
}

func findPromptSkill(name string) (Skill, bool) {
	n := normalizeSkillName(name)
	if n == "" {
		return Skill{}, false
	}
	for _, s := range allSkills() {
		if s.Name == n && s.Prompt != "" {
			return s, true
		}
	}
	return Skill{}, false
}

// expandSkillInput checks whether input starts with /<skill>.
// If matched to a skill with a prompt (e.g. /goal or a user-learned /örnekişlem),
// returns the expanded prompt text and true.
func expandSkillInput(input string) (string, string, bool) {
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/") {
		return input, "", false
	}
	first, rest, _ := strings.Cut(trimmed, " ")
	sk, ok := findPromptSkill(first)
	if !ok {
		return input, "", false
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return sk.Prompt, "/" + sk.Name, true
	}
	return sk.Prompt + "\n\nUser request:\n" + rest, "/" + sk.Name, true
}

func formatSkillsSummary() string {
	var b strings.Builder
	b.WriteString("Available skills & commands:\n")
	for _, s := range allSkills() {
		tag := ""
		if !s.Builtin {
			tag = " [learned]"
		}
		fmt.Fprintf(&b, "- /%s%s — %s\n", s.Name, tag, s.Description)
	}
	b.WriteString("\nTip: Tell Vaio naturally to learn a workflow (e.g. \"bu yaptığımız işlemi /örnek olarak öğren\"), or use /learn <name> <instructions>.")
	return b.String()
}
