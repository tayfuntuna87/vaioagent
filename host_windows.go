package main

import (
	"context"
	"os/exec"
	"syscall"
)

func shell(c context.Context, s string) *exec.Cmd {
	return exec.CommandContext(c, "cmd.exe", "/D", "/C", s)
}
func console() {
	k := syscall.NewLazyDLL("kernel32.dll")
	for _, name := range []string{"SetConsoleCP", "SetConsoleOutputCP"} {
		k.NewProc(name).Call(65001)
	}
}
