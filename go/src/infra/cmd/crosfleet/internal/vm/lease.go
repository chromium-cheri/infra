// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"flag"
	"fmt"
	"infra/cmd/crosfleet/internal/common"
	"infra/cmd/crosfleet/internal/site"
	"infra/cmdsupport/cmdlib"
	croscommon "infra/cros/cmd/common_lib/common"
	"infra/libs/vmlab"
	"strings"

	vmapi "infra/libs/vmlab/api"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"google.golang.org/protobuf/types/known/durationpb"
)

const (
	// maxLeaseLengthMinutes is 24 hours in minutes.
	maxLeaseLengthMinutes = 24 * 60
	// Buildbucket priority for vm_leaser builds.
	vmLeaserBuildPriority = 15
	// leaseCmdName is the name of the `crosfleet vm lease` command.
	leaseCmdName = "lease"
	// Default VM pool available for leasing from.
	defaultLeasesPool = "VM_POOL_QUOTA"
)

var lease = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s [FLAGS...]", leaseCmdName),
	ShortDesc: "lease VM for debugging",
	LongDesc: `Lease VM for debugging.

VMs can be leased by Swarming dimensions or by individual VM hostname.
Leasing by dimensions is fastest, since the first available VM matching the
requested dimensions is reserved. 'label-board' and 'label-model' dimensions can
be specified via the -board and -model flags, respectively; other Swarming
dimensions can be specified via the freeform -dim/-dims flags.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &leaseRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.printer.Register(&c.Flags)
		c.leaseFlags.register(&c.Flags)
		return c
	},
}

type leaseRun struct {
	subcommands.CommandRunBase
	leaseFlags
	authFlags authcli.Flags
	envFlags  common.EnvFlags
	printer   common.CLIPrinter
}

func (c *leaseRun) Run(a subcommands.Application, _ []string, env subcommands.Env) int {
	if err := c.innerRun(a, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *leaseRun) innerRun(a subcommands.Application, env subcommands.Env) error {
	if err := c.leaseFlags.validate(&c.Flags); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)

	iapi, err := vmlab.NewInstanceApi(vmapi.ProviderId_VM_LEASER)
	if err != nil {
		return err
	}
	instance, err := iapi.Create(ctx, &vmapi.CreateVmInstanceRequest{
		Config: &vmapi.Config{
			Backend: &vmapi.Config_VmLeaserBackend_{
				VmLeaserBackend: &vmapi.Config_VmLeaserBackend{
					Env: vmapi.Config_VmLeaserBackend_ENV_PRODUCTION,
					VmRequirements: &api.VMRequirements{
						GceImage:                 c.image,
						GceProject:               croscommon.GceProject,
						GceNetwork:               croscommon.GceNetwork,
						GceMachineType:           croscommon.GceMachineType,
						SubnetModeNetworkEnabled: true,
						GceDiskSize:              13,
					},
					LeaseDuration: &durationpb.Duration{
						Seconds: c.durationMins * 60,
					},
				},
			},
		},
	})
	if err != nil {
		return err
	}
	c.printer.WriteTextStdout(fmt.Sprintf("VM created at %s", instance.Ssh.String()))
	c.printer.WriteTextStdout("Visit http://go/chromeos-lab-vms-ssh for up-to-date docs on SSHing to a leased VM")
	return nil
}

// leaseFlags contains parameters for the "vm lease" subcommand.
type leaseFlags struct {
	durationMins int64
	image        string
}

// Registers lease-specific flags.
func (c *leaseFlags) register(f *flag.FlagSet) {
	f.Int64Var(&c.durationMins, "minutes", 60, "Duration of lease in minutes.")
	f.StringVar(&c.image, "image", "", "GCP VM image path")
}

func (c *leaseFlags) validate(f *flag.FlagSet) error {
	var errors []string
	if c.durationMins <= 0 {
		errors = append(errors, "duration should be greater than 0")
	}
	if c.durationMins > maxLeaseLengthMinutes {
		errors = append(errors, fmt.Sprintf("duration cannot exceed %d minutes (%d hours)", maxLeaseLengthMinutes, maxLeaseLengthMinutes/60))
	}

	if len(errors) > 0 {
		return cmdlib.NewUsageError(*f, strings.Join(errors, "\n"))
	}
	return nil
}
