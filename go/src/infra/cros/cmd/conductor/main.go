// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	pb "go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	"go.chromium.org/luci/common/cli"
)

var (
	unmarshaler = jsonpb.Unmarshaler{AllowUnknownFields: true}
)

type collectRun struct {
	subcommands.CommandRunBase
	stdoutLog *log.Logger
	stderrLog *log.Logger
	inputJSON string
}

func cmdCollect() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "collect",
		ShortDesc: "Collect on the specified builds, retrying as configured.",
		CommandRun: func() subcommands.CommandRun {
			c := &collectRun{}
			c.Flags.StringVar(&c.inputJSON, "input_json", "", "Path to JSON proto representing a GenerateTestPlanRequest")
			return c
		}}
}

// validate validates release-specific args for the command.
func (c *collectRun) validate() error {
	if c.inputJSON == "" {
		return fmt.Errorf("--input_json is required")
	}

	return nil
}

func (c *collectRun) readInput() (*pb.ConductorConfig, error) {
	inputBytes, err := ioutil.ReadFile(c.inputJSON)
	if err != nil {
		return nil, fmt.Errorf("Failed reading input_json\n%v", err)
	}
	req := &pb.ConductorConfig{}
	if err := unmarshaler.Unmarshal(bytes.NewReader(inputBytes), req); err != nil {
		return nil, fmt.Errorf("Couldn't decode %s as a ConductorConfig\n%v", c.inputJSON, err)
	}
	return req, nil
}

func (c *collectRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	c.stdoutLog = log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
	c.stderrLog = log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds)

	if err := c.validate(); err != nil {
		c.LogErr(err.Error())
		return 1
	}

	conductorConfig, err := c.readInput()
	if err != nil {
		c.LogErr(err.Error())
		return 2
	}

	if err := c.Collect(conductorConfig); err != nil {
		c.LogErr(err.Error())
		return 3
	}

	return 0
}

// LogOut logs to stdout.
func (t *collectRun) LogOut(format string, a ...interface{}) {
	if t.stdoutLog != nil {
		t.stdoutLog.Printf(format, a...)
	}
}

// LogErr logs to stderr.
func (t *collectRun) LogErr(format string, a ...interface{}) {
	if t.stderrLog != nil {
		t.stderrLog.Printf(format, a...)
	}
}

// GetApplication returns an instance of the application.
func GetApplication() *cli.Application {
	return &cli.Application{
		Name: "conductor",

		Context: func(ctx context.Context) context.Context {
			return ctx
		},

		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			cmdCollect(),
		},
	}
}

func main() {
	app := GetApplication()
	os.Exit(subcommands.Run(app, nil))
}
