// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Represents the CLI command grouping
package cli

import (
	"flag"
	"infra/cros/cmd/ctpv2/executions"

	"log"
	"strings"
)

// CLI command runs CTPv2 in CLI mode. This will only be used for local debugging, not deployment.
type CLICommand struct {
	flagSet *flag.FlagSet
	args    *argsStruct
}

type argsStruct struct {
	// Common input params.
	logPath        string
	inputPath      string
	ctrCipdVersion string
	dockerKeyFile  string
}

func NewCLICommand() *CLICommand {
	cc := &CLICommand{
		flagSet: flag.NewFlagSet("cli", flag.ContinueOnError),
	}

	return cc
}

func (cc *CLICommand) Is(group string) bool {
	return strings.HasPrefix(group, "c")
}

func (cc *CLICommand) Name() string {
	return "cli"
}

func (cc *CLICommand) Init(args []string) error {
	a := argsStruct{}
	cc.args = &a
	cc.flagSet.StringVar(&a.logPath, "log-path", "/tmp", "specify the path to build logs")
	cc.flagSet.StringVar(&a.inputPath, "input", "/tmp/test/ctp2Request", "specify the ctp2 request json input file")
	cc.flagSet.StringVar(&a.ctrCipdVersion, "ctr-version", "prod", "specify the cipd label for cros-tool-runner")
	cc.flagSet.StringVar(&a.dockerKeyFile, "docker-key", "None", "specify the docker key file location")

	err := cc.flagSet.Parse(args)
	if err != nil {
		return err
	}

	return nil
}

// Run runs the commands to publish test results
func (cc *CLICommand) Run() error {
	log.Printf("Running CLI Mode: %s %s %s", cc.args.ctrCipdVersion, cc.args.inputPath, cc.args.dockerKeyFile)
	executions.LocalBuildExecution(cc.args.logPath, cc.args.inputPath, cc.args.ctrCipdVersion, cc.args.dockerKeyFile)

	return nil
}
