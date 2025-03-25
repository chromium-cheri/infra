// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main is the entry point for the adb-logcat binary.
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.chromium.org/chromiumos/test/util/adb"
)

type cliArgs struct {
	logsDir    string
	logCatFile string
	adbAddress string
}

// ParseInputs is a helper method which parses input arguments.
func ParseInputs() (*cliArgs, error) {
	if len(os.Args) < 1 {
		return nil, fmt.Errorf("CLI arguments must be specified")
	}

	args := &cliArgs{}
	for _, val := range os.Args[1:] {
		if strings.Contains(val, "=") {
			tokens := strings.Split(val, "=")

			if len(tokens) <= 1 {
				continue
			}

			switch tokens[0] {
			case "logs-dir":
				args.logsDir = tokens[1]
			case "log-cat-file":
				args.logCatFile = tokens[1]
			case "adb-address":
				args.adbAddress = tokens[1]
			}
		}
	}

	return args, nil
}

// SetUpLog creates a new logger which writes its output stream to the file
// located at <dir>/logs.txt.
func SetUpLog(dir string) (*log.Logger, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory %v: %v", dir, err)
	}

	lfp := filepath.Join(dir, "log.txt")
	lf, err := os.Create(lfp)
	if err != nil {
		return nil, fmt.Errorf("failed to create file %v: %v", lfp, err)
	}

	newLog := log.New(io.MultiWriter(lf, os.Stderr), "<adb-logcat>", log.LstdFlags|log.LUTC)
	newLog.SetFlags(log.LstdFlags | log.Lshortfile | log.Lmsgprefix)

	return newLog, nil
}

func innerRun() error {
	// Fetch the args given to the CLI.
	args, err := ParseInputs()
	if err != nil {
		return err
	}

	// Create the logger to write output to the logs.txt file.
	logger, err := SetUpLog(args.logsDir)
	if err != nil {
		return err
	}

	// Start up the adb auto connect service. This backgrounds a goroutine which
	// automatically reconnects adb when the connection is dropped. This will
	// keep logcat logs flowing in the following loop.
	exit := make(chan struct{})
	adb.KeepAdbAlive(logger, []string{args.adbAddress}, exit)

	// Call adb logcat and redirect the STDOUT to append (>>) to the logcat
	// file. Also, redirect the STDERR to STDOUT (2>&1).
	actualCMD := fmt.Sprintf("adb logcat >>%s 2>&1", args.logCatFile)

	// Endlessly gather logs from `adb logcat`. If the command stops gracefully
	// because of an adb disconnect, there will be no error and the loop will go
	// to the next iteration.
	for {

		// Run the command using bash directly. We need to do this because
		// os/exec does not expand linux globs nor does it handle redirects.
		cmd := exec.Command("bash", "-c", actualCMD)

		// Run the above command and wait for an exit code. Run() is a blocking
		// call and we are using this rather than Start() since we do not want
		// to kick off endless numbers of the `adb logcat` command.
		err := cmd.Run()
		if err != nil {
			return err
		}
	}
}

func main() {
	// This container is admittedly doing funky stuff by directly kicking off
	// commands via "CLI". This worked very well during the prototype stage so
	// it's being continued on here in the gen1 of the service. If possible I
	// will migrate this to using the ADB API that we have made in dev-utils.
	// For now capture any panic which may or may not occur.
	defer func() {
		if err := recover(); err != nil {
			fmt.Fprintf(os.Stderr, "panic: %s\n", err)
			os.Exit(1)
		}
	}()

	// Call the actual main and handle any errors
	if err := innerRun(); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}
