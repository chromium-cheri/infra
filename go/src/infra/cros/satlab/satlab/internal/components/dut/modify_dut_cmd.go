// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"infra/cmdsupport/cmdlib"
	"infra/cros/dutstate"
	"infra/cros/satlab/satlab/internal/components/ufs"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
)

// ModifyDUTCmd is the command that modifies fields for a satlab DUT.
var ModifyDUTCmd = &subcommands.Command{
	UsageLine: "dut [options ...]",
	ShortDesc: "Modify a Satlab DUT",
	CommandRun: func() subcommands.CommandRun {
		c := &modifyDUT{}
		registerModifyDUTFlags(c)
		return c
	},
}

// modifyDUT is the 'satlab modify dut' command. Its fields are the command line arguments.
type modifyDUT struct {
	modifyDUTFlags
}

// Run is the main entrypoint to 'satlab modify dut'.
func (c *modifyDUT) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of 'satlab modify dut'.
func (c *modifyDUT) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := context.Background()

	ef := c.envFlags
	ufs, err := ufs.NewUFSClient(ctx, ef.GetUFSService(), &c.authFlags)
	if err != nil {
		cmdlib.PrintError(a, errors.Reason("Error connecting to UFS: %s", err).Err())
		return err
	}
	dutName := c.name
	err = updateDUTStateToUFS(ctx, &c.authFlags, ufs, dutName, c.status)
	if err != nil {
		return err
	}
	return nil
}

// updateDUTStateToUFS send DUT state to the UFS service.
func updateDUTStateToUFS(ctx context.Context, authFlags *authcli.Flags, ufs ufs.UFSClient, dutName string, dutState string) error {
	err := dutstate.Update(ctx, ufs, dutName, dutstate.State(dutState))
	if err != nil {
		return errors.Annotate(err, "save local state").Err()
	}
	return nil
}
