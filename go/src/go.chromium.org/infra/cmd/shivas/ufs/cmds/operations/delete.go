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
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/switches"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/vlan"
	"go.chromium.org/infra/cmd/shivas/ufs/subcmds/vm"
)

type delete struct {
	subcommands.CommandRunBase
}

// DeleteCmd contains delete command specification
var DeleteCmd = &subcommands.Command{
	UsageLine: "delete <sub-command>",
	ShortDesc: "Delete a resource/entity",
	LongDesc: `Delete a
	machine/rack/kvm/rpm/switch/drac/nic
	host/vm
	asset/dut/cachingservice
	machine-prototype/rack-prototype/chromeplatform/vlan`,
	CommandRun: func() subcommands.CommandRun {
		c := &delete{}
		return c
	},
}

type deleteApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *delete) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&deleteApp{*d}, args)
}

// GetCommands lists all the subcommands under delete
func (c deleteApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		asset.DeleteAssetCmd,
		dut.DeleteDUTCmd,
		machine.DeleteMachineCmd,
		host.DeleteHostCmd,
		kvm.DeleteKVMCmd,
		rpm.DeleteRPMCmd,
		switches.DeleteSwitchCmd,
		drac.DeleteDracCmd,
		nic.DeleteNicCmd,
		vm.DeleteVMCmd,
		rack.DeleteRackCmd,
		machineprototype.DeleteMachineLSEPrototypeCmd,
		rackprototype.DeleteRackLSEPrototypeCmd,
		chromeplatform.DeleteChromePlatformCmd,
		cachingservice.DeleteCachingServiceCmd,
		vlan.DeleteVlanCmd,
	}
}

// GetName is cli.Application interface implementation
func (c deleteApp) GetName() string {
	return "delete"
}
