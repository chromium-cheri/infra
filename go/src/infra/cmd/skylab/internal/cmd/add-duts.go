// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/golang/protobuf/jsonpb"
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

// AddDuts subcommand: AddDuts a DUT to a drone.
var AddDuts = &subcommands.Command{
	UsageLine: "add-duts [-specs-file SPECS_PATH]",
	ShortDesc: "add new DUT(s)",
	LongDesc: `Add new DUT(s).

By default, this subcommand opens up your favourite text editor to enter the
initial specs for the new DUT. Use -specs-file to run non-interactively.

The newly added DUT is also assigned to a drone so that it can execute tasks.`,
	CommandRun: func() subcommands.CommandRun {
		c := &addDutsRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.specsFile, "specs-file", "",
			`Path to a file containing initial DUT inventory specification.
This file must contain one or more inventory.DeviceUnderTest JSON-encoded
protobuf messages.

The JSON-encoding for protobuf messages is described at
https://developers.google.com/protocol-buffers/docs/proto3#json

The protobuf definition of inventory.DeviceUnderTest is part of
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/
    libs/skylab/inventory/device.proto`)
		c.Flags.BoolVar(&c.follow, "follow", true, "Tail the deploy task created for DUT addition.")
		return c
	},
}

type addDutsRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	specsFile string
	follow    bool
}

func (c *addDutsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *addDutsRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var err error
	var duts []*inventory.DeviceUnderTest

	if c.specsFile == "" {
		if duts, err = getDutsDataFromUser(); err != nil {
			return err
		}
	} else {
		if duts, err = c.parseSpecsFile(); err != nil {
			return err
		}
	}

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

func (c *addDutsRun) triggerDeploy(ctx context.Context, ic fleet.InventoryClient, dut *inventory.DeviceUnderTest) (string, error) {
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

func (c *addDutsRun) parseSpecsFile() ([]*inventory.DeviceUnderTest, error) {
	text, err := ioutil.ReadFile(c.specsFile)
	if err != nil {
		return nil, errors.Annotate(err, "parse specs file").Err()
	}
	return duttemplate.Parse(string(text))
}

func getDutsDataFromUser() ([]*inventory.DeviceUnderTest, error) {
	var nd inventory.DeviceUnderTest
	if err := jsonpb.Unmarshal(strings.NewReader(newDutTemplate), &nd); err != nil {
		return nil, errors.Annotate(err, "get duts data").Err()
	}

	t, err := duttemplate.New([]*inventory.DeviceUnderTest{&nd}, newDutHelpText)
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

const placeholderText = "PLACEHOLDER"
const newDutHelpText = `A simple template for a new DUT is provided below.

All PLACEHOLDERs must be replaced with values relevant to your DUT.
Copy the template before editing to add more than one DUT.`
const newDutTemplate = `{
  "common": {
	"id": "DO NOT MODIFY. WILL BE AUTO-GENERATED.",
    "environment": "ENVIRONMENT_PROD",
    "hostname": "PLACEHOLDER",
    "labels": {
      "board": "PLACEHOLDER",
      "model": "PLACEHOLDER",
      "criticalPools": [
        "DUT_POOL_SUITES"
      ]
    },
    "attributes": [
      {
        "key": "servo_host",
        "value": "PLACEHOLDER"
      },
      {
        "key": "servo_port",
        "value": "PLACEHOLDER"
      },
      {
        "key": "servo_serial",
        "value": "PLACEHOLDER"
      }
    ]
  }
}`
