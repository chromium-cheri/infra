// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"flag"
	"fmt"
	"infra/cmd/crosfleet/internal/common"
	"infra/cmdsupport/cmdlib"
	"strings"

	croscommon "infra/cros/cmd/common_lib/common"
	"infra/libs/vmlab"
	vmapi "infra/libs/vmlab/api"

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
	if err := c.abandonFlags.validate(&c.Flags); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)

	iapi, err := vmlab.NewInstanceApi(vmapi.ProviderId_VM_LEASER)
	if err != nil {
		return err
	}

	if err := iapi.Delete(ctx, &vmapi.VmInstance{
		Name: c.name,
		Config: &vmapi.Config{
			Backend: &vmapi.Config_VmLeaserBackend_{
				VmLeaserBackend: &vmapi.Config_VmLeaserBackend{
					Env: vmapi.Config_VmLeaserBackend_ENV_STAGING,
					VmRequirements: &api.VMRequirements{
						GceProject: croscommon.GceProject,
					},
				},
			},
		},
		GceRegion: c.region,
	}); err != nil {
		return err
	}

	c.printer.WriteTextStdout("Successfully abandoned VM %s", c.name)
	return nil
}

// abandonFlags contains parameters for the "vm abandon" subcommand.
type abandonFlags struct {
	name   string
	region string
}

// Registers abandon-specific flags.
func (c *abandonFlags) register(f *flag.FlagSet) {
	f.StringVar(&c.name, "name", "", "Name of the instance to abandon")
	f.StringVar(&c.region, "region", "", "Region of the instance to abandon")
}

func (c *abandonFlags) validate(f *flag.FlagSet) error {
	var errors []string
	if len(c.name) == 0 {
		errors = append(errors, "instance name must not be empty")
	}
	if len(c.region) == 0 {
		errors = append(errors, "region must not be empty")
	}

	if len(errors) > 0 {
		return cmdlib.NewUsageError(*f, strings.Join(errors, "\n"))
	}
	return nil
}
