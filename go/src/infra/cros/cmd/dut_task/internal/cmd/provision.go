// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"

	"github.com/maruel/subcommands"
)

// Provision subcommand.
var Provision = &subcommands.Command{
	UsageLine: "provision [-output-format FORMAT] DUT_HOSTNAME BOARD CHROMEOS_VERSION LOG_FILE",
	ShortDesc: "provision the DUT with specified ChromeOS version.",
	LongDesc: `provision the DUT with specified ChromeOS version.
	
The command try to provision the DUT with specified version of ChromeOS image
(e.g. R12-34567.0.0). The provision log goes to LOG_FILE.

Before exit, the command prints out the structured provision data and result
using specified format (default: JSON).`,

	CommandRun: func() subcommands.CommandRun {
		c := &provisionRun{}
		c.Flags.StringVar(&c.outputFormat, "output-format", "JSON", outputFormatTypeUsage())
		return c
	},
}

func outputFormatTypeUsage() string {
	return fmt.Sprintf("Format used to print out structured result.")
}

type provisionRun struct {
	subcommands.CommandRunBase
	outputFormat string
}

func (c *provisionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *provisionRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	dutName := c.Flags.Args()[0]
	board := c.Flags.Args()[1]
	crosVersion := c.Flags.Args()[2]
	logFile := c.Flags.Args()[3]
	if c.outputFormat == "" {
		c.outputFormat = "JSON"
	}
	fmt.Printf("Provision DUT %s with image %s:%s, save logs to %s, and print result in %s.\n", dutName, board, crosVersion, logFile, c.outputFormat)
	return nil
}

func (c *provisionRun) validateArgs() error {
	if len(c.Flags.Args()) != 4 {
		return errors.New("must specify all of DUT hostname, board, ChromeOS image verasion and log file")
	}
	return nil
}
