// Copyright 2022 The ChromiumOS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements the `cros try` CLI, which enables users to
// run ChromeOS builders with certain common configurations.
package main

import (
	"log"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
)

var (
	// StdoutLog contains the stdout logger for this package.
	StdoutLog *log.Logger
	// StderrLog contains the stderr logger for this package.
	StderrLog *log.Logger
)

// LogOut logs to stdout.
func LogOut(format string, a ...interface{}) {
	if StdoutLog != nil {
		StdoutLog.Printf(format, a...)
	}
}

// LogErr logs to stderr.
func LogErr(format string, a ...interface{}) {
	if StderrLog != nil {
		StderrLog.Printf(format, a...)
	}
}

type tryApplication struct {
	*cli.Application
	stdoutLog *log.Logger
	stderrLog *log.Logger
}

func newApplication() *cli.Application {
	return &cli.Application{
		Name:  "try",
		Title: "cros try CLI",
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			getCmdRelease(),
		},
	}
}

// Main is the main entrypoint to the application.
func main() {
	s := &tryApplication{
		newApplication(),
		log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds),
		log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds),
	}
	os.Exit(subcommands.Run(s, nil))
}
