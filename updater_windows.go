//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func startSelfUpdateAndRestart(newBin []byte) (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	staged := exe + ".new"
	if err := os.WriteFile(staged, newBin, 0755); err != nil {
		return "", false
	}

	batPath := filepath.Join(os.TempDir(), fmt.Sprintf("vaio-self-update-%d.bat", os.Getpid()))
	bat := fmt.Sprintf("@echo off\r\n"+
		"timeout /t 1 /nobreak >nul\r\n"+
		":retry\r\n"+
		"move /y \"%s\" \"%s\" >nul 2>&1\r\n"+
		"if errorlevel 1 (\r\n"+
		"  timeout /t 1 /nobreak >nul\r\n"+
		"  goto retry\r\n"+
		")\r\n"+
		"start \"\" \"%s\"\r\n"+
		"del /f /q \"%%~f0\" >nul 2>&1\r\n", staged, exe, exe)
	if err := os.WriteFile(batPath, []byte(bat), 0600); err != nil {
		_ = os.Remove(staged)
		return "", false
	}
	cmd := exec.Command("cmd.exe", "/C", batPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		_ = os.Remove(staged)
		_ = os.Remove(batPath)
		return "", false
	}
	return exe, true
}
