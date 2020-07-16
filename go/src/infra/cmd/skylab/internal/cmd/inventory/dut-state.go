// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	// "context"
	"fmt"
	// "os"
	// "strings"

	// "github.com/golang/protobuf/jsonpb"
	// "github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	// invV2Api "infra/appengine/cros/lab_inventory/api/v1"
	// fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	skycmdlib "infra/cmd/skylab/internal/cmd/cmdlib"
	"infra/cmd/skylab/internal/site"
	// "infra/cmd/skylab/internal/userinput"
	"infra/cmdsupport/cmdlib"
	// "infra/libs/skylab/inventory"
	ufsProto "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	// ufsUtil "infra/unifiedfleet/app/util"
)

// DutState subcommand: set and get dut_state of the DUT from UFS.
var DutState = &subcommands.Command{
	UsageLine: "dut-state [FLAGS...]",
	ShortDesc: "set and get state for a DUT",
	LongDesc:  `Set and get state for the DUT from UFS.`,
	CommandRun: func() subcommands.CommandRun {
		c := &dutStateRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.state, "state", "",
			`provide new state for the DUT`)
		return c
	},
}

type dutStateRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  skycmdlib.EnvFlags
	state     string
}

// Run implements the subcommands.CommandRun interface.
func (c *dutStateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *dutStateRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) == 0 {
		return fmt.Errorf("Expected an args to provide host")
	}
	if len(args) > 1 {
		return fmt.Errorf("Unexpected args: %s", args)
	}
	host := skycmdlib.FixSuspiciousHostname(args[0])
	if host == "" {
		return fmt.Errorf("Please provice the host")
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()

	ufsClient := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UFSService,
		Options: site.DefaultPRPCOptions,
	})
	resourceName := "hosts/" + host
	if c.state != "" {
		stateValue, ok := ufsProto.State_value[c.state]
		if !ok {
			names := ""
			for _, name := range ufsProto.State_name {
				names += name + "\n"
			}
			return errors.Annotate(err, "Provided wrong state! Please select from:\n %s", names).Err()
		}
		res, err := ufsClient.UpdateState(ctx, &ufsAPI.UpdateStateRequest{
			State: &ufsProto.StateRecord{
				ResourceName: resourceName,
				State:        ufsProto.State(stateValue), //ufsProto.State_STATE_SERVING,
			},
		})
		if err != nil {
			return errors.Annotate(err, "failed to get state for %s from UFS inventory system", host).Err()
		}
		fmt.Fprintf(a.GetOut(), "response from update => %v\n", res)
	}
	res, err := ufsClient.GetState(ctx, &ufsAPI.GetStateRequest{
		ResourceName: resourceName,
	})
	if err != nil {
		return errors.Annotate(err, "failed to get state for %s from UFS inventory system", host).Err()
	}
	fmt.Fprintf(a.GetOut(), "response from get => %v\n", res)

	fmt.Fprintf(a.GetOut(), "Need think about next\n")
	return nil
}
