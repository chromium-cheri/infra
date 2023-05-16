// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	"infra/cros/dutstate"
	"infra/cros/satlab/satlab/internal/components/ufs"
	"infra/cros/satlab/satlab/internal/site"
	ufsProto "infra/unifiedfleet/api/v1/models"
)

// UpdateDUTCmd is the command that updates fields for a satlab DUT.
var UpdateDUTCmd = &subcommands.Command{
	UsageLine: "dut [options ...]",
	ShortDesc: "Update a Satlab DUT's state",
	CommandRun: func() subcommands.CommandRun {
		c := &updateDUT{}
		registerUpdateDutFlags(c)
		return c
	},
}

// UpdateDUT is the 'satlab update dut' command. Its fields are the command line arguments.
type updateDUT struct {
	updateDUTFlags
}

// Run is the main entrypoint to 'satlab update dut'.
func (c *updateDUT) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	// Confirm required args are provided and no argument conflicts
	if err := c.validateArgs(); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		cmdlib.PrintError(a, err)
		return 1
	}
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of 'satlab update dut'.
func (c *updateDUT) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, c.ufs_namespace)
	dockerHostBoxIdentifier, err := getDockerHostBoxIdentifier(c.commonFlags)
	if err != nil {
		return errors.Annotate(err, "update dut").Err()
	}

	ef := c.envFlags
	ufs, err := ufs.NewUFSClient(ctx, ef.GetUFSService(), &c.authFlags)
	if err != nil {
		cmdlib.PrintError(a, errors.Reason("Error connecting to UFS: %s", err).Err())
		return err
	}

	qualifiedHostname := site.MaybePrepend(site.Satlab, dockerHostBoxIdentifier, c.hostname)
	err = updateDUTStateToUFS(ctx, &c.authFlags, ufs, qualifiedHostname, c.state)
	if err != nil {
		return err
	}
	return nil
}

func (c *updateDUT) validateArgs() error {
	if c.hostname == "" {
		return errors.Reason("-hostname not specified").Err()
	}
	if c.state == "" {
		return errors.Reason("-state not specified").Err()
	}
	if dutstate.ConvertToUFSState(dutstate.State(c.state)) == ufsProto.State_STATE_UNSPECIFIED {
		return errors.Reason("-state is not valid").Err()
	}
	if c.ufs_namespace == "" {
		c.ufs_namespace = c.envFlags.GetNamespace()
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
