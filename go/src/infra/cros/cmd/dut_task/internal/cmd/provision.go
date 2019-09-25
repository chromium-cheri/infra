// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"

	"github.com/maruel/subcommands"
)

// The information needed to retrieve an image.
type imageInfo struct {
	Board     string
	BuildType string
	Release   string
	Version   string
}

func (i *imageInfo) String() string {
	return fmt.Sprintf("%s-%s/%s-%s", i.Board, i.BuildType, i.Release, i.Version)
}

// Provision subcommand.
var Provision = &subcommands.Command{
	UsageLine: "provision [-output-format FORMAT] DUT_HOSTNAME BOARD BUILD_TYPE CHROMEOS_RELEASE VERSION LOG_FILE",
	ShortDesc: "provision the DUT with specified ChromeOS version.",
	LongDesc: `provision the DUT with specified ChromeOS version.

The command try to provision the DUT with specified version of ChromeOS image.
The provision log goes to LOG_FILE.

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
	image := &imageInfo{
		c.Flags.Args()[1],
		c.Flags.Args()[2],
		c.Flags.Args()[3],
		c.Flags.Args()[4],
	}
	logFile := c.Flags.Args()[5]
	if c.outputFormat == "" {
		c.outputFormat = "JSON"
	}
	fmt.Printf("Input args: DUT:%s image:%s, log:%s, result format:%s.\n", dutName, image, logFile, c.outputFormat)

	return nil
}

func (c *provisionRun) validateArgs() error {
	if len(c.Flags.Args()) != 6 {
		return errors.New("must specify all of DUT hostname, board, build type, ChromeOS release, image version and log file")
	}
	return nil
}
