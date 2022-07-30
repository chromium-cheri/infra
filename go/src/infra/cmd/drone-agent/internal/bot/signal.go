// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package bot

import (
	"fmt"
	"log"
	"time"

	"golang.org/x/sys/unix"
)

// Terminate implements Bot.
func (b realBot) Terminate() error {
	log.Printf("Terminating bot %s", b.config.BotID)
	err := b.cmd.Process.Signal(unix.SIGTERM)
	if err != nil {
		return fmt.Errorf("SIGTERM bot %s: %s", b.config.BotID, err)
	}
	go func() {
		select {
		case <-b.terminated:
			log.Printf("Terminated bot %s", b.config.BotID)
		case <-time.After(GraceInterval):
			// Kill the bot process group, not the bot itself only.
			// Note the negative sign which indicates it's a group id.
			if err := unix.Kill(-b.cmd.Process.Pid, unix.SIGKILL); err != nil {
				log.Printf("Error killing bot %s: %s", b.config.BotID, err)
			}
			log.Printf("Killed bot %s", b.config.BotID)
		}
	}()
	return nil
}
