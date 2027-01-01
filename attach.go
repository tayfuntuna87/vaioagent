package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func loadAttachmentFile(path string) (docText string, imgDataURL string, displayName string, err error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", "", "", fmt.Errorf("file path is empty")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", "", "", err
	}
	if info.IsDir() {
		return "", "", "", fmt.Errorf("path is a folder, not a file")
	}
	displayName = filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(path))
	mime := ""
	switch ext {
	case ".png":
		mime = "image/png"
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	case ".webp":
		mime = "image/webp"
	case ".gif":
		mime = "image/gif"
	case ".bmp":
		mime = "image/bmp"
	}
	if mime != "" {
		if info.Size() > 6*1024*1024 {
			return "", "", "", fmt.Errorf("image too large (max 6 MB)")
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return "", "", "", err
		}
		return "", "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), displayName, nil
	}
	if info.Size() > 512*1024 {
		return "", "", "", fmt.Errorf("document too large (max 512 KB)")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", "", err
	}
	text := string(b)
	if len([]rune(text)) > 24000 {
		text = string([]rune(text)[:24000]) + "\n… [truncated]"
	}
	return fmt.Sprintf("[Attached document: %s]\n```\n%s\n```", displayName, text), "", displayName, nil
}
