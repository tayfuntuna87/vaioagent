package main

import (
	"context"
	"os/exec"
)

func shell(c context.Context, s string) *exec.Cmd { return exec.CommandContext(c, "/bin/sh", "-c", s) }
func console()                                    {}
