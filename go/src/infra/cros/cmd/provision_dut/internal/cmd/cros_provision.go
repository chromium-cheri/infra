// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"log"
	"os"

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
	return fmt.Sprintf("%s-%s/R%s-%s", i.Board, i.BuildType, i.Release, i.Version)
}

// CrosProvision subcommand.
var CrosProvision = &subcommands.Command{
	UsageLine: "cros [-logfile LOGFILE] -build_type BUILD_TYPE -release CHROMEOS_RELEASE -version VERSION DUT_HOSTNAME",
	ShortDesc: "provision the DUT with specified ChromeOS version.",
	LongDesc: `provision the DUT with specified ChromeOS version.

The command try to provision the DUT with specified version of ChromeOS image.
The provision log goes to LOG_FILE.

Before exit, the command prints out the structured provision data and result
using JSON format.`,

	CommandRun: func() subcommands.CommandRun {
		c := &crosProvisionRun{}
		// We get board info from the DUT directly, so no need to be passed in.
		c.Flags.StringVar(&c.buildType, "build_type", "", "The build type of the image to provision, e.g. release.")
		c.Flags.StringVar(&c.release, "release", "", "The release of the image to provision, e.g. 79.")
		c.Flags.StringVar(&c.version, "version", "", "The version of the image to provision, e.g. 12345.0.0.")
		c.Flags.StringVar(&c.logfile, "logfile", "<stdout>", "The path of the log file.")
		return c
	},
}

type crosProvisionRun struct {
	subcommands.CommandRunBase
	buildType string
	release   string
	version   string
	logfile   string
}

func (c *crosProvisionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *crosProvisionRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	dutName := c.Flags.Args()[0]
	image := &imageInfo{
		"TBD",
		c.buildType,
		c.release,
		c.version,
	}
	if c.logfile == "<stdout>" {
		log.SetOutput(os.Stdout)
	} else {
		file, err := os.OpenFile(c.logfile, os.O_WRONLY|os.O_CREATE, 0755)
		if err != nil {
			return err
		}
		defer file.Close()

		log.SetOutput(file)
	}
	log.Printf("Input args: DUT:%s image:%s, log:%s.\n", dutName, image, c.logfile)

	return nil
}

func (c *crosProvisionRun) validateArgs() error {
	if len(c.Flags.Args()) != 1 {
		return errors.New("must specify the DUT hostname")
	}
	if c.buildType == "" || c.release == "" || c.version == "" {
		return errors.New("must specify all of -build_type, -release, and -version")
	}
	return nil
}
