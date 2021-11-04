// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/labpack/tlw"
	kclient "infra/cros/karte/client"
	"infra/cros/recovery"
	"infra/cros/recovery/karte"
)

// Local is the command to run labpack locally.
var Local = &subcommands.Command{
	UsageLine: "local",
	ShortDesc: "Run labpack locally",
	LongDesc:  "Run labpack locally.",
	CommandRun: func() subcommands.CommandRun {
		return &localRun{}
	},
}

// LocalRun stores the command line arguments for running labpack locally.
type localRun struct {
	subcommands.CommandRunBase
}

// Run takes arguments and returns an exit status.
func (c *localRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun takes arguments and returns an error.
func (c *localRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	return runLocalLabpack(ctx)
}

// RunLocalLabpack is the entrypoint to labpack.
func runLocalLabpack(ctx context.Context) error {
	access, err := tlw.NewAccess(ctx, nil)
	if err != nil {
		return err
	}
	defer access.Close()

	metrics, err := karte.NewMetrics(ctx, kclient.DevConfig(auth.Options{}))
	if err != nil {
		return err
	}

	runArgs := &recovery.RunArgs{
		UnitName:              "",
		TaskName:              "",
		Access:                access,
		Logger:                nil,
		ShowSteps:             false,
		Metrics:               metrics,
		EnableRecovery:        false,
		EnableUpdateInventory: false,
		ConfigReader:          nil,
	}
	if err := recovery.Run(ctx, runArgs); err != nil {
		return err
	}
	return nil
}
