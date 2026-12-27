//go:build !windows && !linux

package main

func runGUI(c config) bool { return false }
