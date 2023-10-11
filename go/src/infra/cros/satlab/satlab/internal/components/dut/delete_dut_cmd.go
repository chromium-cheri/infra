// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	"infra/cros/satlab/common/dut"
	"infra/cros/satlab/common/services/ufs"
	"infra/cros/satlab/common/utils/executor"
	ufsModels "infra/unifiedfleet/api/v1/models"
	ufsUtil "infra/unifiedfleet/app/util"
)

// DeleteDUTCmd is the implementation of the "satlab delete DUT" command.
var DeleteDUTCmd = &subcommands.Command{
	UsageLine: "dut [options ...]",
	ShortDesc: "Delete a Satlab DUT",
	CommandRun: func() subcommands.CommandRun {
		c := &deleteDUTCmd{}
		registerShivasFlags(c)

		c.Flags.BoolVar(&c.Full, "full", false, "whether to use a full/cascading delete for DUTs")
		c.Flags.StringVar(&c.SatlabID, "satlab-id", "", "the ID for the satlab in question")
		c.Flags.StringVar(&c.Namespace, "namespace", "", "namespace where data resides.")
		return c
	},
}

// DeleteDUT holds the arguments that are needed for the delete DUT command.
type deleteDUTCmd struct {
	shivasDeleteDUT

	dut.DeleteDUT
}

// Run attempts to delete a DUT and returns an exit status.
func (c *deleteDUTCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the delete command.
func (c *deleteDUTCmd) innerRun(a subcommands.Application, positionalArgs []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx, c.envFlags.GetNamespace())

	ufs, err := ufs.NewUFSClient(ctx, c.envFlags.GetUFSService(), &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "get dut").Err()
	}

	res, err := c.TriggerRun(ctx, &executor.ExecCommander{}, ufs, positionalArgs)

	printReuslt(res)

	return err
}

// printReuslt print the delete DUTs result.
// it shows which Dut pass, and fail
func printReuslt(res *dut.DeleteDUTResult) {
	printMachineLSEs(res.Machines)
	fmt.Printf("\nSuccessfully deleted DUT(s):\n")
	fmt.Printf("%v\n", res.Duts.Pass)
	fmt.Printf("\nFailed to delete DUT(s):\n")
	fmt.Printf("%v\n", res.Duts.Fail)

	fmt.Printf("\nSuccessfully deleted Assets(s):\n")
	fmt.Printf("%v\n", res.Assets.Pass)
	fmt.Printf("Failed to delete Assets(s):\n")
	fmt.Printf("%v\n\n", res.Assets.Fail)

	fmt.Printf("\nSuccessfully deleted Racks(s):\n")
	fmt.Printf("%v\n", res.Racks.Pass)
	fmt.Printf("Failed to delete Racks(s):\n")
	fmt.Printf("%v\n\n", res.Racks.Fail)
}

func printMachineLSEs(machineLSEs []*ufsModels.MachineLSE) {
	for i, m := range machineLSEs {
		m.Name = ufsUtil.RemovePrefix(m.Name)
		PrintProtoJSON(m)
		if i < len(machineLSEs)-1 {
			fmt.Printf(",\n")
		}
	}
}

// PrintProtoJSON prints proto as a JSON object.
func PrintProtoJSON(pm proto.Message) {
	m := protojson.MarshalOptions{
		Indent:          "\t",
		EmitUnpopulated: true,
	}
	fmt.Print(m.Format(pm))
}
