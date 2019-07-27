// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
	"infra/libs/skylab/inventory"
)

// QuickAddDuts subcommand: add several new DUTs to the inventory and skip
// time-consuming steps (installing firmware, installing test image, and staging image to USB)
// This command is intended to be used only for migrating duts from autotest to skylab.
var QuickAddDuts = &subcommands.Command{
	UsageLine: "quick-add-duts [FLAGS...]",
	ShortDesc: "add new DUTs skipping OS, firmware, and image download",
	LongDesc: `add new DUTs to the inventory only. Don't perform expensive operations
(updating OS, updating firmware, downloading an image). 'quick-add-duts' should only be used
if the DUTs were successfully deployed to autotest prior to adding them to skylab.`,
	CommandRun: func() subcommands.CommandRun {
		c := &quickAddDutsRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.Var(flag.CommaList(&c.newSpecsFiles), "specs-files",
			`comma-delimited list of paths to files containing DUT inventory specification.
Each file must contain one inventory.DeviceUnderTest JSON-encoded protobuf
message.

The JSON-encoding for protobuf messages is described at
https://developers.google.com/protocol-buffers/docs/proto3#json

The protobuf definition of inventory.DeviceUnderTest is part of
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/libs/skylab/inventory/device.proto`)
		c.Flags.BoolVar(&c.tail, "tail", false, "wait for the deployment task to complete.")
		return c
	},
}

type quickAddDutsRun struct {
	subcommands.CommandRunBase
	authFlags     authcli.Flags
	envFlags      envFlags
	newSpecsFiles []string
	tail          bool
}

// Run implements the subcommands.CommandRun interface.
func (c *quickAddDutsRun) Run(app subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(app, args, env); err != nil {
		PrintError(app.GetErr(), err)
		return 1
	}
	return 0
}

func (c *quickAddDutsRun) innerRun(app subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) > 0 {
		return NewUsageError(c.Flags, "unexpected positional args: %s", args)
	}

	ctx := cli.GetContext(app, c, env)
	hc, err := httpClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	envFlags := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    envFlags.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	specs, err := getSpecs(c.newSpecsFiles)
	if err != nil {
		return err
	}
	for _, spec := range specs {
		// TODO(crbug/950553): Will be ignored by crosskylabadmin, but must be included.
		setIgnoredID(spec)
	}

	deploymentID, err := quickAddTriggerDeploy(ctx, ic, specs)
	if err != nil {
		return err
	}
	ds, err := ic.GetDeploymentStatus(ctx, &fleet.GetDeploymentStatusRequest{DeploymentId: deploymentID})
	if err != nil {
		return err
	}
	if err := printDeploymentStatus(app.GetOut(), deploymentID, ds); err != nil {
		return err
	}

	if c.tail {
		return tailDeployment(ctx, app.GetOut(), ic, deploymentID, ds)
	}
	return nil
}

// getSpecs parses the DeviceUnderTest from specsFile, or from the user.
//
// If c.specsFile is provided, it is parsed.
// If c.specsFile is "", getSpecs() obtains the specs interactively from the user.
func getSpecs(paths []string) ([]*inventory.DeviceUnderTest, error) {
	specs := make([]*inventory.DeviceUnderTest, len(paths))
	for idx, path := range paths {
		parsed, err := parseSpecsFile(path)
		if err != nil {
			return nil, err
		}
		specs[idx] = parsed
	}
	return specs, nil
}

// triggerDeploy kicks off a DeployDut attempt via crosskylabadmin.
//
// This function returns the deployment task ID for the attempt.
func quickAddTriggerDeploy(ctx context.Context, ic fleet.InventoryClient, specs []*inventory.DeviceUnderTest) (string, error) {
	newSpecs := make([][]byte, len(specs))
	for idx, spec := range specs {
		serialized, err := proto.Marshal(spec.GetCommon())
		if err != nil {
			return "", errors.Annotate(err, "trigger deploy").Err()
		}
		newSpecs[idx] = serialized
	}

	resp, err := ic.DeployDut(ctx, &fleet.DeployDutRequest{
		NewSpecs: newSpecs,
		Actions: &fleet.DutDeploymentActions{
			StageImageToUsb:  true,
			InstallFirmware:  false,
			InstallTestImage: false,
		},
		Options: &fleet.DutDeploymentOptions{
			AssignServoPortIfMissing: true,
		},
	})
	if err != nil {
		return "", errors.Annotate(err, "trigger deploy").Err()
	}
	return resp.GetDeploymentId(), nil
}
