// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package bot

import (
	"log"

	"github.com/shirou/gopsutil/process"
	"golang.org/x/sys/unix"
)

// Terminate implements Bot.
func (b realBot) Terminate() error {
	log.Printf("Terminating bot %s", b.config.BotID)
	return b.cmd.Process.Signal(unix.SIGTERM)
}

func (b realBot) Kill() {
	log.Printf("Try killing bot %s and its descendants", b.config.BotID)
	p, err := process.NewProcess(int32(b.cmd.Process.Pid))
	if err != nil {
		log.Printf("Failed to create process object for %s: %s", b.config.BotID, err)
		return
	}
	tryKillProcessTree(p)
}

// tryKillProcessTree kills the process tree led by specified process at the
// best effort.
// We ignore any errors happened during the operation and doesn't commit to
// kill all descendants successfully.
func tryKillProcessTree(p *process.Process) {
	// Stop the process first so it won't spawn new children during the killing.
	if err := p.Suspend(); err != nil {
		log.Printf("Suspend %q: %s", p, err)
		return
	}
	// Get children of current process and recursively kill them.
	// Don't use `process.Children` method of gopsutil since which depends on
	// `pgrep` command.
	allProc, err := process.Processes()
	if err != nil {
		log.Printf("Get all processes: %s", err)
		return
	}
	for _, proc := range allProc {
		ppid, err := proc.Ppid()
		if err != nil {
			continue
		}
		if ppid == p.Pid {
			tryKillProcessTree(proc)
		}
	}
	if err := p.Kill(); err != nil {
		log.Printf("Kill %q: %s", p, err)
	}
}
