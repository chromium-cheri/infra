// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package machine

import (
	"encoding/json"
	"fmt"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// GetMachineCmd get machine by given name.
var GetMachineCmd = &subcommands.Command{
	UsageLine: "machine {Machine name}",
	ShortDesc: "Get machine details by name",
	LongDesc: `Get machine details by name.

Example:

shivas get machine {Machine name}
Gets the machine and prints the output in JSON format.`,
	CommandRun: func() subcommands.CommandRun {
		c := &getMachine{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}

type getMachine struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
}

func (c *getMachine) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *getMachine) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UnifiedFleet service %s\n", e.UnifiedFleetService)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})
	machineRes, err := ic.GetMachine(ctx, &ufsAPI.GetMachineRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineCollection, args[0]),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get machine").Err()
	}
	machineRes.Name = ufsUtil.RemovePrefix(machineRes.Name)
	m := make(map[string]string)
	m["machine"] = machineRes.GetName()
	machinelseRes, err := ic.QueryResourceByPropertyName(ctx, &ufsAPI.QueryResourceByPropertyNameRequest{
		ResourceName: ufsAPI.HostResource,
		PropertyMap:  m,
		KeysOnly:     false,
	})
	if err != nil {
		return errors.Annotate(err, "Failed to query machinelse").Err()
	}
	if c.commonFlags.Verbose() {
		if machinelseRes != nil && len(machinelseRes.GetMachineLSEResult().GetMachineLSEs()) > 1 {
			fmt.Printf("More than one host associated with this machine. Data discrepancy warning.\n%s\n", machinelseRes)
		}
	}
	if len(machinelseRes.GetMachineLSEResult().GetMachineLSEs()) > 0 {
		return printMachineFull(machineRes, machinelseRes.GetMachineLSEResult().GetMachineLSEs()[0])
	}
	utils.PrintProtoJSON(machineRes)
	fmt.Println()
	return nil
}

func (c *getMachine) validateArgs() error {
	if c.Flags.NArg() == 0 {
		return cmdlib.NewUsageError(c.Flags, "Please provide the machine name or deployed machine hostname.")
	}
	return nil
}

func printMachineFull(machine *ufspb.Machine, machinelse *ufspb.MachineLSE) error {
	jm := jsonpb.Marshaler{
		EnumsAsInts: false,
		Indent:      "\t",
	}
	machineJSON, err := jm.MarshalToString(machine)
	if err != nil {
		return errors.Annotate(err, "Failed to marshal machineJSON").Err()
	}
	machinelseJSON, err := jm.MarshalToString(machinelse)
	if err != nil {
		return errors.Annotate(err, "Failed to marshal machineLSEJSON").Err()
	}
	machineout := map[string]interface{}{}
	if err := json.Unmarshal([]byte(machineJSON), &machineout); err != nil {
		return errors.Annotate(err, "Failed to unmarshal machineJSON").Err()
	}
	machinelseout := map[string]interface{}{}
	if err := json.Unmarshal([]byte(machinelseJSON), &machinelseout); err != nil {
		return errors.Annotate(err, "Failed to unmarshal machinelseJSON").Err()
	}
	machineout["host"] = machinelseout
	outputJSON, err := json.MarshalIndent(machineout, "", "\t")
	if err != nil {
		return errors.Annotate(err, "Failed to unmarshal final machine output").Err()
	}
	fmt.Printf("%s", outputJSON)
	fmt.Println()
	return nil
}
