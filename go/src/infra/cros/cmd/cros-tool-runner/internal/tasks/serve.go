// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"
	"infra/cros/cmd/cros-tool-runner/internal/v2/server"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
)

type runServeCmd struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	port      int
}

func Serve(authOpts auth.Options) *subcommands.Command {
	const serveDesc = `serve,

	Tool used to start cros-tool-runner v2 services.

	Example:
	cros-tool-runner serve
	`

	c := &runServeCmd{}
	return &subcommands.Command{
		UsageLine: "serve",
		ShortDesc: "serve starts CTRv2 services",
		LongDesc:  serveDesc,
		CommandRun: func() subcommands.CommandRun {
			c.authFlags.Register(&c.Flags, authOpts)
			c.Flags.IntVar(&c.port, "port", 8082, "port number server listens to")
			return c
		},
	}
}

// Run executes the tool.
func (c *runServeCmd) Run(subcommands.Application, []string, subcommands.Env) int {
	err := SetUpLog("./")
	if err != nil {
		log.Printf("error during setting up log for ctr: %s", err.Error())
	}
	return server.StartServer(c.port)
}

// SetUpLog sets up the logging
func SetUpLog(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %v: %v", dir, err)
	}
	lfp := filepath.Join(dir, "log.txt")
	lf, err := os.Create(lfp)
	if err != nil {
		return fmt.Errorf("failed to create file %v: %v", lfp, err)
	}

	// Set the file globally to record all logging
	log.SetOutput(io.MultiWriter(lf, os.Stderr))
	log.SetFlags(log.LstdFlags | log.LUTC | log.Lshortfile)

	return nil
}
