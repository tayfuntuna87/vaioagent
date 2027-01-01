package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func definitions() []any {
	var all []any
	for _, spec := range [][]string{
		{"read_file", "Read UTF-8 file", "path"},
		{"list_dir", "List folder entries and sizes", "path"},
		{"write_file", "Write UTF-8 file", "path", "content"},
		{"run_shell", "Run a shell command", "command"},
		{"save_skill", "Learn and save a reusable /skill workflow for future use", "name", "description", "prompt"},
	} {
		p := map[string]any{}
		for _, k := range spec[2:] {
			p[k] = map[string]string{"type": "string"}
		}
		if disabled[spec[0]] {
			continue
		}
		all = append(all, map[string]any{"type": "function", "function": map[string]any{"name": spec[0], "description": spec[1], "parameters": map[string]any{"type": "object", "properties": p, "required": spec[2:]}}})
	}
	return all
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if (unicode.IsControl(r) && r != '\n' && r != '\t') || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
}
func limit(s string) string {
	r := []rune(s)
	if len(r) > 7960 {
		return string(r[:7960]) + "\n… [çıktı kısaltıldı]"
	}
	return s
}

type capture struct{ strings.Builder }

func (b *capture) Write(p []byte) (int, error) {
	n := len(p)
	if left := 32000 - b.Len(); left > 0 {
		if n > left {
			p = p[:left]
		}
		b.Builder.Write(p)
	}
	return n, nil
}
func run(a call) (string, error) {
	if disabled[a.Function.Name] {
		return "", fmt.Errorf("araç kapalı")
	}
	var x struct {
		Path, Command, Name, Description, Prompt string
		Content                                  *string
	}
	if json.Unmarshal([]byte(a.Function.Arguments), &x) != nil {
		return "", fmt.Errorf("geçersiz parametre")
	}
	if a.Function.Name == "save_skill" {
		sk, err := saveUserSkill(x.Name, x.Description, x.Prompt)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Skill saved as /%s — %s", sk.Name, sk.Description), nil
	}
	if a.Function.Name == "run_shell" {
		if x.Command == "" {
			return "", fmt.Errorf("komut eksik")
		}
		fmt.Printf("Komut: %+q\n", x.Command)
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cmd := shell(ctx, x.Command)
		cmd.WaitDelay = time.Second
		for _, v := range os.Environ() {
			if !strings.HasPrefix(strings.ToUpper(v), "OPENCODE_API_KEY=") {
				cmd.Env = append(cmd.Env, v)
			}
		}
		var b capture
		cmd.Stdout = &b
		cmd.Stderr = &b
		e := cmd.Run()
		if ctx.Err() != nil {
			e = fmt.Errorf("60 saniye zaman aşımı")
		}
		return strings.ToValidUTF8(b.String(), "�"), e
	}
	if strings.TrimSpace(x.Path) == "" {
		return "", fmt.Errorf("yol eksik")
	}
	path := filepath.Clean(x.Path)
	fmt.Printf("Yol: %q\n", path)
	switch a.Function.Name {
	case "read_file":
		f, e := os.Open(path)
		if e != nil {
			return "", e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 32000))
		if len(b) == 32000 {
			for i := 0; i < 3 && !utf8.Valid(b); i++ {
				b = b[:len(b)-1]
			}
		}
		if !utf8.Valid(b) {
			return "", fmt.Errorf("UTF-8 metin değil")
		}
		return string(b), e
	case "list_dir":
		f, e := os.Open(path)
		if e != nil {
			return "", e
		}
		defer f.Close()
		var b strings.Builder
		for b.Len() < 32000 {
			entries, e := f.Readdir(64)
			if e == io.EOF {
				break
			}
			if e != nil {
				return "", e
			}
			for _, v := range entries {
				if v.IsDir() {
					fmt.Fprintln(&b, v.Name()+"/")
				} else {
					fmt.Fprintf(&b, "%s  %d B\n", v.Name(), v.Size())
				}
			}
		}
		return b.String(), nil
	case "write_file":
		if x.Content == nil {
			return "", fmt.Errorf("içerik eksik")
		}
		fmt.Println(clean(limit(*x.Content)))
		if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
			return "", e
		}
		if e := os.WriteFile(path, []byte(*x.Content), 0600); e != nil {
			return "", e
		}
		return "Kaydedildi.", nil
	}
	return "", fmt.Errorf("bilinmeyen araç")
}
