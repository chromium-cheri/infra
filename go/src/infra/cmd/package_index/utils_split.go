package main

import (
	"log"
	"runtime"

	"github.com/google/shlex"
)

// ShellSplit splits cmd into a parsed list of args.
func ShellSplit(cmd string) []string {
	if runtime.GOOS == "windows" {
		return WindowsShellSplit(cmd)
	}
	return shlex.Split(cmd)
}

// WindowsShellSplit splits cmd into a parsed list of args.
func WindowsShellSplit(cmd string) []string {
	if runtime.GOOS != "windows" {
		log.Fatal("Not running on windows")
	}
	return nil
}
