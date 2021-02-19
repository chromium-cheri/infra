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
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/machine"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/machineprototype"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/nic"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/rack"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/rackprototype"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/rpm"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/stableversion"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/static"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/switches"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/vlan"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/vm"
)

type get struct {
	subcommands.CommandRunBase
}

// GetCmd contains get command specification
var GetCmd = &subcommands.Command{
	UsageLine: "get <sub-command>",
	ShortDesc: "Get details of a resource/entity",
	LongDesc: `Get details for
	machine/rack/kvm/rpm/switch/drac/nic
	host/vm/vm-slots
	asset/dut/cachingservice
	machine-prototype/rack-prototype/platform/vlan`,
	CommandRun: func() subcommands.CommandRun {
		c := &get{}
		return c
	},
}

type getApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *get) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&getApp{*d}, args)
}

// GetCommands lists all the subcommands under get
func (c getApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		asset.GetAssetCmd,
		dut.GetDutCmd,
		cachingservice.GetCachingServiceCmd,
		machine.GetMachineCmd,
		host.GetHostCmd,
		kvm.GetKVMCmd,
		rpm.GetRPMCmd,
		switches.GetSwitchCmd,
		drac.GetDracCmd,
		nic.GetNicCmd,
		vm.GetVMCmd,
		vm.ListVMSlotCmd,
		rack.GetRackCmd,
		machineprototype.GetMachineLSEPrototypeCmd,
		rackprototype.GetRackLSEPrototypeCmd,
		chromeplatform.GetChromePlatformCmd,
		vlan.GetVlanCmd,
		stableversion.GetStableVersionCmd,
		static.GetStatesCmd,
		static.GetZonesCmd,
	}
}

// GetName is cli.Application interface implementation
func (c getApp) GetName() string {
	return "get"
}
