// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"flag"
	"fmt"
	"infra/cmd/crosfleet/internal/common"
	"infra/cmdsupport/cmdlib"
	croscommon "infra/cros/cmd/common_lib/common"
	"infra/libs/vmlab"
	"sort"
	"strings"

	vmapi "infra/libs/vmlab/api"
	"infra/vm_leaser/client"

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

VMs can be leased by either specifying a VM board via -board or a VM image name
via -image.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &leaseRun{}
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

	var image string
	if c.board != "" {
		latestImage, err := getLatestImage(c.board)
		if err != nil {
			return err
		}
		image = latestImage
	} else {
		vmLeaser, err := client.NewClient(ctx, client.LocalConfig())
		if err != nil {
			return err
		}
		c.printer.WriteTextStdout(fmt.Sprintf("Importing VM image for build %s\nThis will take about 5 minutes if the image was not imported before.", c.build))
		resp, err := vmLeaser.VMLeaserClient.ImportImage(ctx, &api.ImportImageRequest{
			ImagePath: c.build,
		})
		if err != nil {
			return fmt.Errorf("Image import returned error: %w\nPlease verify if the build path is correct.", err)
		}
		image = resp.ImageName
	}
	c.printer.WriteTextStdout(fmt.Sprintf("Leasing VM with image %s", image))

	imageName := fmt.Sprintf("projects/%s/global/images/%s", croscommon.GceProject, image)
	instance, err := iapi.Create(ctx, &vmapi.CreateVmInstanceRequest{
		Config: &vmapi.Config{
			Backend: &vmapi.Config_VmLeaserBackend_{
				VmLeaserBackend: &vmapi.Config_VmLeaserBackend{
					Env: vmapi.Config_VmLeaserBackend_ENV_LOCAL,
					VmRequirements: &api.VMRequirements{
						GceImage:                 imageName,
						GceProject:               croscommon.GceProject,
						GceNetwork:               croscommon.GceNetwork,
						GceMachineType:           croscommon.GceMachineTypeN14,
						SubnetModeNetworkEnabled: true,
						GceDiskSize:              13,
					},
					LeaseDuration: &durationpb.Duration{
						Seconds: c.durationMins * 60,
					},
					TestingClient: api.VMTestingClient_VM_TESTING_CLIENT_CROSFLEET,
				},
			},
		},
	})
	if err != nil {
		return err
	}
	c.printer.WriteTextStdout("Successfully created VM")
	c.printer.WriteTextStdout(fmt.Sprintf("Instance name: %s", instance.GetName()))
	c.printer.WriteTextStdout(fmt.Sprintf("Region: %s", instance.GetGceRegion()))
	c.printer.WriteTextStdout(fmt.Sprintf("IP address: %s", instance.Ssh.GetAddress()))
	c.printer.WriteTextStdout(fmt.Sprintf("SSH port: %d", instance.Ssh.GetPort()))
	c.printer.WriteTextStdout(fmt.Sprintf("Lease time: %d minutes", c.durationMins))
	c.printer.WriteTextStdout("Visit http://go/chromeos-lab-vms-ssh for up-to-date docs on SSHing to a leased VM")
	return nil
}

// getLatestImage retrieves the latest VM image for a specific board.
func getLatestImage(board string) (string, error) {
	iapi, err := vmlab.NewImageApi(vmapi.ProviderId_CLOUDSDK)
	if err != nil {
		return "", err
	}

	images, err := iapi.ListImages(fmt.Sprintf("(labels.build-type:release AND labels.board:%s)", board))
	if err != nil {
		return "", err
	}
	if len(images) == 0 {
		return "", fmt.Errorf("Cannot find any images for board %s", board)
	}
	sort.SliceStable(images, func(i, j int) bool {
		return images[i].GetTimeCreated().AsTime().Before(images[j].GetTimeCreated().AsTime())
	})
	return images[0].GetName(), nil
}

// leaseFlags contains parameters for the "vm lease" subcommand.
type leaseFlags struct {
	durationMins int64
	board        string
	build        string
}

// Registers lease-specific flags.
func (c *leaseFlags) register(f *flag.FlagSet) {
	f.Int64Var(&c.durationMins, "minutes", 60, "Duration of lease in minutes.")
	f.StringVar(&c.board, "board", "", "Board name for the VM image, for example betty-arc-r, the latest release image will be used")
	f.StringVar(&c.build, "build", "", "Build path of the VM image, for example betty-arc-r-release/R119-15626.0.0, should not be used with -board")
}

func (c *leaseFlags) validate(f *flag.FlagSet) error {
	var errors []string
	if c.durationMins <= 0 {
		errors = append(errors, "duration should be greater than 0")
	}
	if c.durationMins > maxLeaseLengthMinutes {
		errors = append(errors, fmt.Sprintf("duration cannot exceed %d minutes (%d hours)", maxLeaseLengthMinutes, maxLeaseLengthMinutes/60))
	}
	if c.board == "" && c.build == "" {
		errors = append(errors, "either -board or -build must be specified")
	}
	if c.board != "" && c.build != "" {
		errors = append(errors, "-board and -build should not be used together")
	}

	if len(errors) > 0 {
		return cmdlib.NewUsageError(*f, strings.Join(errors, "\n"))
	}
	return nil
}
