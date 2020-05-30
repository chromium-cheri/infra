// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !windows

package bot

import (
	"log"
	"time"

	"golang.org/x/sys/unix"
)

// Terminate implements Bot.
func (b realBot) Terminate() error {
	err := b.cmd.Process.Signal(unix.SIGTERM)

	// Fail to send SIGTERM to the process, trigger SIGKILL instantly.
	if err != nil {
		log.Println("Fail to send SIGTERM to bot proccess. Send SIGKILL instead.")
		return b.cmd.Process.Kill()
	}

	done := make(chan error)
	go func() { done <- b.cmd.Wait() }()

	// Make timeout for process.
	timeout := time.After(5 * time.Minute)
	select {
	case <-timeout:
		// Bot fails to stop after 5 minutes, trigger SIGKILL.
		log.Println("Bot failed to stop gracefully. Using SIGKILL instead.")
		return b.cmd.Process.Kill()
	case err := <-done:
		if err != nil {
			return err
		}
	}
	return err
}
