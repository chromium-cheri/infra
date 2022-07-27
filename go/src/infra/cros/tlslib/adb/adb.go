// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package adb enables controlling android devices through remote adb server.
package adb

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// Command creates an ADB command over ssh.
func Command(ctx context.Context, client *ssh.Client, args ...string) Cmd {
	sshCmd := SSHCmd{client: client, cmd: "adb", Args: args}
	return &sshCmd
}

// Command creates an ADB command over ssh.
func BashCommand(ctx context.Context, client *ssh.Client, cmd string, args ...string) Cmd {
	sshCmd := SSHCmd{client: client, cmd: cmd, Args: args}
	return &sshCmd
}

// KillADBServer kills the existing ADB server over ssh if it is running.
func KillADBServer(ctx context.Context, client *ssh.Client) error {
	output, err := BashCommand(ctx, client, "pidof", "adb").Output()
	if err != nil {
		// process does not exist.
		return nil
	}

	pidStr := strings.TrimRight(string(output), "\r\n")
	if pidStr == "" {
		return nil
	}
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		return fmt.Errorf("failed to convert pid:%s to integer: %v", pidStr, err)
	}

	// soft kill adb process
	output, err = BashCommand(ctx, client, "kill", strconv.Itoa(pid)).Output()

	// poll under the adb process is gone.
	if err := Poll(ctx, func(ctx context.Context) error {
		_, err2 := BashCommand(ctx, client, "pidof", "adb").Output()

		if err2 != nil {
			// process does not exist.
			return nil
		} else {
			return fmt.Errorf("pid %d is still running", pid)
		}
	}, &PollOptions{Interval: time.Second, Timeout: 15 * time.Second}); err != nil {
		// Hard kill adb process if previous attempts were not successful
		output, _ = BashCommand(ctx, client, "kill", "-SIGKILL", strconv.Itoa(pid)).Output()
	}

	return nil
}

const apkPathPrefix = "/usr/local/libexec/tast/apks/local/cros"

// APKPath returns the absolute path to a helper APK.
func APKPath(value string) string {
	return filepath.Join(apkPathPrefix, value)
}

// LaunchServer installs vendor keys and relaunches the local ADB sever.
// The server must be relaunched to load the vendor keys.
func LaunchADBServer(ctx context.Context, client *ssh.Client) error {

	log.Println("Killing existing ADB server process(es)")
	if err := KillADBServer(ctx, client); err != nil {
		return fmt.Errorf("failed to kill ADB local server: %v", err)
	}

	// If using adb to connect to a phone before a CrOS login we need to create the adb home.
	if err := BashCommand(ctx, client, "mkdir", "-m", "755", "-p", "/run/arc/adb/").Run(); err != nil {
		return fmt.Errorf("failed to create adb home directory: %v", err)
	}

	log.Println("Starting ADB server")
	if err := Command(ctx, client, "start-server").Run(); err != nil {
		return fmt.Errorf("failed starting ADB local server: %v", err)
	}
	return nil
}
