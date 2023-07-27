// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"errors"
	"flag"
	"fmt"

	"infra/cmd/crosfleet/internal/common"
	"infra/cmdsupport/cmdlib"
	croscommon "infra/cros/cmd/common_lib/common"
	"infra/vm_leaser/client"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/cli"
)

const abandonCmd = "abandon"

var abandon = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s [FLAGS...]", abandonCmd),
	ShortDesc: "abandon VMs which were previously leased via 'vm lease'",
	LongDesc: `Abandon VMs which were previously leased via 'vm lease'.

If no hostnames are entered, all pending or active leases by the current user
will be abandoned.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &abandonRun{}
		c.abandonFlags.register(&c.Flags)
		return c
	},
}

type abandonRun struct {
	subcommands.CommandRunBase
	abandonFlags
	printer common.CLIPrinter
}

func (c *abandonRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *abandonRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)

	vmLeaser, err := client.NewClient(ctx, client.LocalConfig())
	if err != nil {
		return err
	}

	vms, err := listLeases(vmLeaser, ctx)
	if err != nil {
		return err
	}

	if len(vms) == 0 {
		return errors.New("No active VM leases")
	}

	deleted := []*api.VM{}
	for _, vm := range vms {
		if c.name != "" && c.name != vm.GetId() {
			continue
		}

		if _, err := vmLeaser.VMLeaserClient.ReleaseVM(ctx, &api.ReleaseVMRequest{
			LeaseId:    vm.GetId(),
			GceProject: croscommon.GceProject,
			GceRegion:  vm.GetGceRegion(),
		}); err != nil {
			return err
		}
		deleted = append(deleted, vm)
	}

	if len(deleted) == 0 {
		return errors.New("No active leased VM with matching criteria")
	}

	c.printer.WriteTextStdout("Abandoned %d VM(s)", len(deleted))
	printVMList(deleted, c.printer.GetOut())

	return nil
}

// abandonFlags contains parameters for the "vm abandon" subcommand.
type abandonFlags struct {
	name string
}

// Registers abandon-specific flags.
func (c *abandonFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.name, "name", "", "Name of the instance to abandon")
}
