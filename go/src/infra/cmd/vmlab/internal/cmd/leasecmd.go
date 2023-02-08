// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"flag"
	"fmt"
	"os"

	"github.com/maruel/subcommands"

	"infra/cmd/vmlab/internal/config"
	"infra/libs/vmlab"
)

var LeaseCmd = &subcommands.Command{
	UsageLine: "lease",
	ShortDesc: "lease a VM",
	CommandRun: func() subcommands.CommandRun {
		c := &leaseRun{}
		c.leaseFlags.register(&c.Flags)
		return c
	},
}

type leaseFlags struct {
	configName string
	input      string
	output     string
}

func (c *leaseFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.configName, "config", "", "Config name to use")
	f.StringVar(&c.input, "input", "", "Input json file")
	f.StringVar(&c.output, "output", "", "Ouptut json file")
}

type leaseRun struct {
	subcommands.CommandRunBase
	leaseFlags
}

func (c *leaseRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if c.leaseFlags.configName == "" {
		fmt.Fprintln(os.Stderr, "Config name must be set.")
		return 1
	}
	createConfig, ok := config.ConfigMapping[c.leaseFlags.configName]
	if !ok {
		fmt.Fprintln(os.Stderr, "cannot find config.")
		return 1
	}
	if c.leaseFlags.input == "" {
		fmt.Fprintln(os.Stderr, "Input must be set.")
	}
	if c.leaseFlags.output == "" {
		fmt.Fprintln(os.Stderr, "Output must be set.")
	}
	ins, err := vmlab.NewInstanceApi(createConfig.ProviderId)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot create instance: %v", err)
	}
	createdInstance, err := ins.Create(nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create instance: %v", err)
	}
	fmt.Printf("%v", createdInstance)
	return 0
}
