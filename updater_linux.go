//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func startSelfUpdateAndRestart(newBin []byte) (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	if realExe, err := filepath.EvalSymlinks(exe); err == nil {
		exe = realExe
	}

	pid := os.Getpid()
	tmpDir := os.TempDir()
	staged := filepath.Join(tmpDir, fmt.Sprintf("vaio-agent-new-%d", pid))
	if err := os.WriteFile(staged, newBin, 0755); err != nil {
		return "", false
	}

	// Check if target directory is directly writable by the current user.
	directWritable := false
	probe := exe + fmt.Sprintf(".probe-%d", pid)
	if err := os.WriteFile(probe, []byte("ok"), 0755); err == nil {
		_ = os.Remove(probe)
		directWritable = true
	}

	// Preserve CLI args (e.g. --web or default GUI)
	var relaunchArgs []string
	for _, a := range os.Args[1:] {
		relaunchArgs = append(relaunchArgs, shQuote(a))
	}
	relaunchCmd := shQuote(exe)
	if len(relaunchArgs) > 0 {
		relaunchCmd += " " + strings.Join(relaunchArgs, " ")
	}

	var installBlock string
	if directWritable {
		installBlock = fmt.Sprintf(`mv -f %s %s && chmod 0755 %s`, shQuote(staged), shQuote(exe), shQuote(exe))
	} else {
		// System-wide install (e.g. /usr/local/bin/vaio_agent): elevate cleanly on antiX/Debian.
		swapCmd := fmt.Sprintf("mv -f %s %s && chmod 0755 %s", shQuote(staged), shQuote(exe), shQuote(exe))
		installBlock = fmt.Sprintf(`if command -v pkexec >/dev/null 2>&1; then
  pkexec /bin/sh -c %s
elif command -v gksu >/dev/null 2>&1; then
  gksu -- "/bin/sh -c %s"
elif command -v gksudo >/dev/null 2>&1; then
  gksudo -- "/bin/sh -c %s"
elif command -v x-terminal-emulator >/dev/null 2>&1; then
  x-terminal-emulator -e sh -c %s
else
  sudo /bin/sh -c %s
fi`, shQuote(swapCmd), strings.ReplaceAll(swapCmd, `"`, `\"`), strings.ReplaceAll(swapCmd, `"`, `\"`), shQuote("sudo sh -c "+shQuote(swapCmd)), shQuote(swapCmd))
	}

	scriptPath := filepath.Join(tmpDir, fmt.Sprintf("vaio-self-update-%d.sh", pid))
	script := fmt.Sprintf(`#!/bin/sh
OLD_PID=%d
i=0
while kill -0 "$OLD_PID" 2>/dev/null && [ "$i" -lt 40 ]; do
  sleep 0.15
  i=$((i + 1))
done
%s
rm -f %s %s
nohup %s >/dev/null 2>&1 &
`, pid, installBlock, shQuote(staged), shQuote(scriptPath), relaunchCmd)

	if err := os.WriteFile(scriptPath, []byte(script), 0700); err != nil {
		_ = os.Remove(staged)
		return "", false
	}

	cmd := exec.Command("/bin/sh", scriptPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = os.Remove(staged)
		_ = os.Remove(scriptPath)
		return "", false
	}
	return exe, true
}
