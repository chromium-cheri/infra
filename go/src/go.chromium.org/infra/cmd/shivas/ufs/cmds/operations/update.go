// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package operations

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"

	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/asset"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/cachingservice"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/chromeplatform"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/drac"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/dut"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/host"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/kvm"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/labstation"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/machine"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/machineprototype"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/nic"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/rack"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/rackprototype"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/rpm"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/switches"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/vlan"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/vm"
)

type update struct {
	subcommands.CommandRunBase
}

// UpdateCmd contains update command specification
var UpdateCmd = &subcommands.Command{
	UsageLine: "update <sub-command>",
	ShortDesc: "Update details of a resource/entity",
	LongDesc: `Update details for
	machine/rack/kvm/rpm/switch/drac/nic
	host/vm
	asset/dut/labstation/cachingservice
	machine-prototype/rack-prototype/chromeplatform/vlan`,
	CommandRun: func() subcommands.CommandRun {
		c := &update{}
		return c
	},
}

type updateApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *update) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&updateApp{*d}, args)
}

// GetCommands lists all the subcommands under update
func (c updateApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		asset.UpdateAssetCmd,
		dut.UpdateDUTCmd,
		labstation.UpdateLabstationCmd,
		cachingservice.UpdateCachingServiceCmd,
		machine.UpdateMachineCmd,
		host.UpdateHostCmd,
		kvm.UpdateKVMCmd,
		rpm.UpdateRPMCmd,
		switches.UpdateSwitchCmd,
		drac.UpdateDracCmd,
		nic.UpdateNicCmd,
		vm.UpdateVMCmd,
		rack.UpdateRackCmd,
		machineprototype.UpdateMachineLSEPrototypeCmd,
		rackprototype.UpdateRackLSEPrototypeCmd,
		chromeplatform.UpdateChromePlatformCmd,
		vlan.UpdateVlanCmd,
	}
}

// GetName is cli.Application interface implementation
func (c updateApp) GetName() string {
	return "update"
}
