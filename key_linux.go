package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func keyPath() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(p, "vaio-agent", "api_key"), nil
}

func storeKey(k string) error {
	p, e := keyPath()
	if e != nil {
		return e
	}
	k = strings.TrimSpace(k)
	if k == "" {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, []byte(k), 0600)
}

func loadKey() string {
	p, e := keyPath()
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func geminiKeyPath() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(p, "vaio-agent", "gemini_api_key"), nil
}

func storeGeminiKey(k string) error {
	p, e := geminiKeyPath()
	if e != nil {
		return e
	}
	k = strings.TrimSpace(k)
	if k == "" {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, []byte(k), 0600)
}

func loadGeminiKey() string {
	p, e := geminiKeyPath()
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func syntheticKeyPath() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(p, "vaio-agent", "synthetic_api_key"), nil
}

func storeSyntheticKey(k string) error {
	p, e := syntheticKeyPath()
	if e != nil {
		return e
	}
	k = strings.TrimSpace(k)
	if k == "" {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, []byte(k), 0600)
}

func loadSyntheticKey() string {
	p, e := syntheticKeyPath()
	if e != nil {
		return ""
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func openPage(url string) {
	cmd := exec.Command("xdg-open", url)
	_ = cmd.Start()
}
