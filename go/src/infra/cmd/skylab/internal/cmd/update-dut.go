// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/duttemplate"
	"infra/cmd/skylab/internal/site"
	"infra/cmd/skylab/internal/texteditor"
	"infra/libs/skylab/inventory"
)

// UpdateDut subcommand: UpdateDut a DUT to a drone.
var UpdateDut = &subcommands.Command{
	UsageLine: "update-dut [-new-specs-file SPECS_PATH] HOSTNAME",
	ShortDesc: "update an existing DUT",
	LongDesc: `Update existing DUT's inventory information.

By default, this subcommand opens up your favourite text editor to enter the
new specs for the DUT requested. Use -new-specs-file to run non-interactively.`,
	CommandRun: func() subcommands.CommandRun {
		c := &updateDutRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.newSpecsFile, "new-specs-file", "",
			`Path to a file containing updated DUT inventory specification.
This file must contain one inventory.DeviceUnderTest JSON-encoded protobuf
message.

The JSON-encoding for protobuf messages is described at
https://developers.google.com/protocol-buffers/docs/proto3#json

The protobuf definition of inventory.DeviceUnderTest is part of
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/
    libs/skylab/inventory/device.proto`)
		c.Flags.BoolVar(&c.follow, "follow", true, "Tail the deploy task created for DUT update.")
		return c
	},
}

type updateDutRun struct {
	subcommands.CommandRunBase
	authFlags    authcli.Flags
	envFlags     envFlags
	newSpecsFile string
	follow       bool
}

func (c *updateDutRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *updateDutRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return NewUsageError(c.Flags, "want HOSTNAME for exactly one DUT to update, got %d", len(args))
	}
	hostname := args[0]

	ctx := cli.GetContext(a, c, env)
	hc, err := httpClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	oldSpecs, err := getDutInfo(ctx, ic, hostname)
	if err != nil {
		return err
	}

	var duts []*inventory.DeviceUnderTest

	if c.newSpecsFile == "" {
		if duts, err = getUpdatedDutDataFromUser(oldSpecs); err != nil {
			return err
		}
	} else {
		if duts, err = c.parseSpecsFile(); err != nil {
			return err
		}
	}

	for _, d := range duts {
		deploymentID, err := c.triggerDeploy(ctx, ic, d)
		if err != nil {
			return err
		}
		fmt.Printf("Triggered deploy for %s. Deployment ID: %s", d.GetCommon().GetHostname(), deploymentID)
	}

	// TODO: Follow progress of deploy attempt.

	return nil
}

func (c *updateDutRun) triggerDeploy(ctx context.Context, ic fleet.InventoryClient, dut *inventory.DeviceUnderTest) (string, error) {
	ns, err := proto.Marshal(dut)
	if err != nil {
		return "", errors.Annotate(err, "trigger deploy").Err()
	}

	resp, err := ic.DeployDut(ctx, &fleet.DeployDutRequest{
		NewSpecs: ns,
	})
	if err != nil {
		return "", errors.Annotate(err, "trigger deploy").Err()
	}
	return resp.GetDeploymentId(), nil
}

func (c *updateDutRun) parseSpecsFile() ([]*inventory.DeviceUnderTest, error) {
	text, err := ioutil.ReadFile(c.newSpecsFile)
	if err != nil {
		return nil, errors.Annotate(err, "parse specs file").Err()
	}
	return duttemplate.Parse(string(text))
}

func getUpdatedDutDataFromUser(dut *inventory.DeviceUnderTest) ([]*inventory.DeviceUnderTest, error) {
	t, err := duttemplate.New([]*inventory.DeviceUnderTest{dut}, newDutHelpText)
	if err != nil {
		return nil, errors.Annotate(err, "get duts data").Err()
	}

	r, err := texteditor.Run(strings.NewReader(t))
	if err != nil {
		return nil, errors.Annotate(err, "get duts data").Err()
	}

	i, err := ioutil.ReadAll(r)
	if err != nil {
		return nil, errors.Annotate(err, "get duts data").Err()
	}

	return duttemplate.Parse(string(i))
}
