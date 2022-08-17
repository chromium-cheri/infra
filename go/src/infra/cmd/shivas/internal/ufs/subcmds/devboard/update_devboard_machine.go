// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devboard

import (
	"fmt"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// UpdateDevboardMachineCmd updates the devboard machine for a given name.
var UpdateDevboardMachineCmd = &subcommands.Command{
	UsageLine:  "devboard-machine ...",
	ShortDesc:  "Update devboard machine details by filters",
	LongDesc:   cmdhelp.UpdateADMText,
	CommandRun: updateADMCommandRun,
}

func updateADMCommandRun() subcommands.CommandRun {
	c := &updateDevboardMachine{}
	c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
	c.envFlags.Register(&c.Flags)
	c.commonFlags.Register(&c.Flags)

	c.Flags.StringVar(&c.name, "name", "", "The name of the devboard machine to update.")
	c.Flags.StringVar(&c.zone, "zone", "", cmdhelp.ZoneHelpText)
	c.Flags.StringVar(&c.rackName, "rack", "", "The rack to add the devboard machine to. "+cmdhelp.ClearFieldHelpText)
	c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Name(s) of tag(s). Can be specified multiple times. "+cmdhelp.ClearFieldHelpText)
	c.Flags.StringVar(&c.state, "state", "", cmdhelp.StateHelp)
	c.Flags.StringVar(&c.boardType, "type", "", "The type of devboard. Supported values: "+strings.Join(supportedBoardTypes, ", "))
	c.Flags.StringVar(&c.ultradebug, "ultradebug", "", "UltraDebug serial.")
	return c
}

type updateDevboardMachine struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
	outputFlags site.OutputFlags

	newSpecsFile string

	name       string
	zone       string
	rackName   string
	tags       []string
	state      string
	boardType  string
	ultradebug string
}

func (c *updateDevboardMachine) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *updateDevboardMachine) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := c.envFlags.Namespace()
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.commonFlags.Verbose() {
		fmt.Printf("Using UFS service %s\n", e.UnifiedFleetService)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})

	var machine ufspb.Machine
	c.parseArgs(&machine)

	_, err = utils.PrintExistingDevboardMachine(ctx, ic, machine.Name)
	if err != nil {
		return err
	}

	machine.Name = ufsUtil.AddPrefix(ufsUtil.MachineCollection, machine.Name)
	if !ufsUtil.ValidateTags(machine.Tags) {
		return fmt.Errorf(ufsAPI.InvalidTags)
	}
	res, err := ic.UpdateMachine(ctx, &ufsAPI.UpdateMachineRequest{
		Machine: &machine,
		// XXXXXXXXXXXx
		UpdateMask: utils.GetUpdateMask(&c.Flags, map[string]string{
			"zone":       "zone",
			"rack":       "rack",
			"tag":        "tags",
			"state":      "resource_state",
			"type":       "xxxxxx",
			"ultradebug": "xxxxxxxxx",
		}),
	})
	if err != nil {
		return err
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The devboard machine after update:")
	utils.PrintProtoJSON(res, !utils.NoEmitMode(false))
	fmt.Println("Successfully updated the devboard machine: ", res.Name)
	return nil
}

func (c *updateDevboardMachine) parseArgs(machine *ufspb.Machine) {
	devboard := &ufspb.Devboard{}
	machine.Device = &ufspb.Machine_Devboard{
		Devboard: devboard,
	}
	machine.Name = c.name
	machine.Location = &ufspb.Location{}
	if c.zone == utils.ClearFieldValue {
		machine.GetLocation().Zone = ufsUtil.ToUFSZone("")
	} else {
		machine.GetLocation().Zone = ufsUtil.ToUFSZone(c.zone)
	}
	if c.rackName == utils.ClearFieldValue {
		machine.GetLocation().Rack = ""
	} else {
		machine.GetLocation().Rack = c.rackName
	}
	if ufsUtil.ContainsAnyStrings(c.tags, utils.ClearFieldValue) {
		machine.Tags = nil
	} else {
		machine.Tags = c.tags
	}
	machine.ResourceState = ufsUtil.ToUFSState(c.state)

	switch c.boardType {
	case "andreiboard":
		b := &ufspb.Andreiboard{
			UltradebugSerial: c.ultradebug,
		}
		devboard.Board = &ufspb.Devboard_Andreiboard{
			Andreiboard: b,
		}
		if c.ultradebug == utils.ClearFieldValue {
			b.UltradebugSerial = ""
		} else {
			b.UltradebugSerial = c.ultradebug
		}
	case "icetower":
		devboard.Board = &ufspb.Devboard_Icetower{
			Icetower: &ufspb.Icetower{},
		}
	default:
		panic(fmt.Sprintf("Unsupported board type %q", c.boardType))
	}
	machine.Realm = ufsUtil.ToUFSRealm(machine.GetLocation().GetZone().String())
}

func (c *updateDevboardMachine) validateArgs() error {
	if c.name == "" {
		return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n'-name' is required.")
	}
	if c.zone != "" && !ufsUtil.IsUFSZone(ufsUtil.RemoveZonePrefix(c.zone)) {
		return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%q is not a valid zone name, please check help info for '-zone'.", c.zone)
	}
	if c.state != "" && !ufsUtil.IsUFSState(ufsUtil.RemoveStatePrefix(c.state)) {
		return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%q is not a valid state, please check help info for '-state'.", c.state)
	}
	if c.boardType != "" && !isSupportedBoardType(c.boardType) {
		return cmdlib.NewQuietUsageError(c.Flags, "Wrong usage!!\n%q is not a valid board type, please check help info for '-type'.", c.boardType)
	}

	return nil
}
