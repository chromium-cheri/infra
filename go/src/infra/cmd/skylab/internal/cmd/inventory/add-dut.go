// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	skycmdlib "infra/cmd/skylab/internal/cmd/cmdlib"
	"infra/cmd/skylab/internal/cmd/utils"
	inv "infra/cmd/skylab/internal/inventory"
	"infra/cmd/skylab/internal/site"
	"infra/cmd/skylab/internal/userinput"
	"infra/cmdsupport/cmdlib"
	"infra/libs/skylab/inventory"
)

// AddDut subcommand: add a new DUT to inventory and prepare it for tasks.
var AddDut = &subcommands.Command{
	UsageLine: "add-dut [FLAGS...]",
	ShortDesc: "add a new DUT",
	LongDesc: `Add and a new DUT to the inventory and prepare it for tasks.

The default flags prepare the DUT by installing a stable firmware and OS image
to the DUT. These steps may be skipped via flags.
A repair task to validate DUT deployment is aleways triggered after DUT
addition.

By default, this subcommand opens up your favourite text editor to enter the
specs for the new DUT. Use -new-specs-file to run non-interactively.`,
	CommandRun: func() subcommands.CommandRun {
		c := &addDutRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.newSpecsFile, "specs-file", "",
			`Path to a file containing DUT inventory specification.
This file must contain one inventory.DeviceUnderTest JSON-encoded protobuf
message.

The JSON-encoding for protobuf messages is described at
https://developers.google.com/protocol-buffers/docs/proto3#json

The protobuf definition of inventory.DeviceUnderTest is part of
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/libs/skylab/inventory/device.proto`)
		c.Flags.BoolVar(&c.tail, "tail", false, "Wait for the deployment task to complete.")

		c.Flags.BoolVar(&c.skipInstallOS, "skip-install-os", false, `Do not install a stable OS image on the DUT.
This installation is designed for initial deployment, so the DUT need to be
in dev mode and with dev_boot_usb enabled. Please also make sure that
dev_mode_short_delay gbb flag is not set.`)
		c.Flags.BoolVar(&c.skipInstallFirmware, "skip-install-firmware", false, "Do not install a stable firmware on the DUT.")
		c.Flags.BoolVar(&c.skipImageDownload, "skip-image-download", false, `Some DUT preparation steps require downloading OS image onto an external drive
connected to the DUT. This flag disables the download, instead using whatever
image is already downloaded onto the external drive.`)
		c.Flags.BoolVar(&c.mcsv, "m", false, `interpret the specs file as a CSV of DUT descriptions.`)

		c.Flags.BoolVar(&c.skipServoPortAssignment, "skip-servo-port-assign", false, "Do not assign servo port.")
		return c
	},
}

type addDutRun struct {
	subcommands.CommandRunBase
	authFlags    authcli.Flags
	envFlags     skycmdlib.EnvFlags
	newSpecsFile string
	tail         bool
	mcsv         bool

	skipInstallOS           bool
	skipInstallFirmware     bool
	skipImageDownload       bool
	skipServoPortAssignment bool
}

// Run implements the subcommands.CommandRun interface.
func (c *addDutRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *addDutRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var specs []*inventory.DeviceUnderTest
	var err error
	if len(args) > 0 {
		return cmdlib.NewUsageError(c.Flags, "unexpected positional args: %s", args)
	}

	if c.mcsv {
		specs, err = userinput.GetMCSVSpecs(c.newSpecsFile)
		if err != nil {
			return err
		}
	} else {
		s, err := c.getSpecs(a)
		if err != nil {
			return err
		}
		specs = []*inventory.DeviceUnderTest{s}
	}

	// successfully do nothing if there's nothing to do
	if len(specs) == 0 {
		return fmt.Errorf("no specs given")
	}

	for _, spec := range specs {
		setIgnoredID(spec)
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	icV2 := inv.NewInventoryClient(hc, c.envFlags.Env())
	creator, err := utils.NewTaskCreator(ctx, &c.authFlags, c.envFlags)
	if err != nil {
		return err
	}
	passed, failed, err := c.triggerDeploy(ctx, icV2, specs, creator)
	if err != nil {
		return err
	}
	if len(passed) > 0 {
		fmt.Fprintf(a.GetOut(), "Deploy task URL:\t%s\n", creator.SessionTasksURL())
	}
	if len(failed) > 0 {
		fmt.Fprintf(a.GetOut(), "Deployment failures:\n")
		swarmingFailedHosts := make([]*dutFailureInfo, 0)
		inventoryFailedHosts := make([]*dutFailureInfo, 0)
		for _, f := range failed {
			if utils.IsSwarmingTaskErr(f.err) {
				swarmingFailedHosts = append(swarmingFailedHosts, f)
			} else {
				inventoryFailedHosts = append(inventoryFailedHosts, f)
			}
		}
		if len(swarmingFailedHosts) > 0 {
			fmt.Fprintf(a.GetOut(), "DUTs added to the inventory but failed to kick off deployment swarming:\n")
			for _, h := range swarmingFailedHosts {
				fmt.Fprintf(a.GetOut(), "%s: %s\n", h.hostname, h.err.Error())
			}
		}
		if len(inventoryFailedHosts) > 0 {
			fmt.Fprintf(a.GetOut(), "DUTs failed to be added to the inventory:\n")
			for _, h := range inventoryFailedHosts {
				fmt.Fprintf(a.GetOut(), "%s: %s\n", h.hostname, h.err.Error())
			}
		}
	}
	return nil
}

const (
	addDUTHelpText = `* All [PLACEHOLDER] values must be replaced with real values, or those fields
	must be deleted.
* By default, a valid servo_port is auto-generated that is unique to the given
	servo_host. You can force a specific servo_port to be used by supplying it as
	an attribute.`

	addDUTInitialSpecs = `{
	"common": {
		"attributes": [
			{
				"key": "servo_host",
				"value": "[PLACEHOLDER] Unqualified hostname of the servohost"
			},
			{
				"key": "servo_serial",
				"value": "[PLACEHOLDER] serial number of servo"
			}
		],
		"environment": "ENVIRONMENT_PROD",
		"hostname": "[PLACEHOLDER] Required: unqualified hostname of the host",
		"id": "[IGNORED]. Do not edit (crbug.com/950553). ID is auto-generated.",
		"labels": {
			"board": "[PLACEHOLDER] board of the DUT (roughly identifies the portage overlay the OS images come from)",
			"criticalPools": [
				"DUT_POOL_QUOTA"
			],
			"model": "[PLACEHOLDER] model of the DUT (roughly identifies the DUT hardware variant)"
		}
  }
}`
	placeholderTag = "[PLACEHOLDER]"
)

// getSpecs parses the DeviceUnderTest from specsFile, or from the user.
//
// If c.specsFile is provided, it is parsed.
// If c.specsFile is "", getSpecs() obtains the specs interactively from the user.
func (c *addDutRun) getSpecs(a subcommands.Application) (*inventory.DeviceUnderTest, error) {
	if c.newSpecsFile != "" {
		return parseSpecsFile(c.newSpecsFile)
	}
	template := mustParseSpec(addDUTInitialSpecs)
	specs, err := userinput.GetDeviceSpecs(template, addDUTHelpText, userinput.CLIPrompt(a.GetOut(), os.Stdin, true), ensureNoPlaceholderValues)
	if err != nil {
		return nil, err
	}
	return specs, nil
}

func serializeMany(specs []*inventory.DeviceUnderTest) ([][]byte, error) {
	var out [][]byte
	for _, spec := range specs {
		serialized, err := proto.Marshal(spec.GetCommon())
		if err != nil {
			return nil, err
		}
		out = append(out, serialized)
	}
	return out, nil
}

type dutFailureInfo struct {
	hostname string
	err      error
}

// triggerDeploy updates inventory changes and kick off deployment swarming tasks for successfully added DUTs.
func (c *addDutRun) triggerDeploy(ctx context.Context, ic inv.Client, newDUTs []*inventory.DeviceUnderTest, creator *utils.TaskCreator) ([]string, []*dutFailureInfo, error) {
	newSpecs := make([]*inventory.CommonDeviceSpecs, len(newDUTs))
	for i, d := range newDUTs {
		newSpecs[i] = d.GetCommon()
	}

	resp, err := ic.AddDUTs(ctx, newSpecs, c.skipServoPortAssignment)
	if err != nil {
		return nil, nil, errors.Annotate(err, "add DUTs to inventory").Err()
	}

	failed := make([]*dutFailureInfo, 0, len(newDUTs))
	passed := make([]string, 0, len(newDUTs))
	for _, f := range resp.GetFailedDevices() {
		failed = append(failed, &dutFailureInfo{
			hostname: f.GetHostname(),
			err:      errors.New(f.GetErrorMsg()),
		})
	}
	for _, pd := range resp.GetPassedDevices() {
		_, err := creator.DeployTask(ctx, pd.GetId(), c.deployActions())
		if err != nil {
			failed = append(failed, &dutFailureInfo{
				hostname: pd.GetHostname(),
				err:      err,
			})
		} else {
			passed = append(passed, pd.GetHostname())
		}
	}
	return passed, failed, nil
}

func (c *addDutRun) stageImageToUsb() bool {
	if c.skipInstallOS && c.skipInstallFirmware {
		return false
	}
	return !c.skipImageDownload
}

func (c *addDutRun) deployActions() string {
	s := make([]string, 0, 5)
	if c.stageImageToUsb() {
		s = append(s, "stage-usb")
	}
	if !c.skipInstallOS {
		s = append(s, "install-test-image")
		s = append(s, "update-label")
	}
	if !c.skipInstallFirmware {
		s = append(s, "install-firmware")
		s = append(s, "verify-recovery-mode")
	}
	s = append(s, "run-pre-deploy-verification")
	return strings.Join(s, ",")
}

func ensureNoPlaceholderValues(specs *inventory.DeviceUnderTest) error {
	if strings.Contains(proto.MarshalTextString(specs), placeholderTag) {
		return errors.Reason(fmt.Sprintf("%s values not updated", placeholderTag)).Err()
	}
	return nil
}

func setIgnoredID(specs *inventory.DeviceUnderTest) {
	// TODO(crbug/950553) Will be ignored by crosskylabadmin, but must be included.
	v := "IGNORED"
	if specs.Common == nil {
		specs.Common = &inventory.CommonDeviceSpecs{}
	}
	specs.Common.Id = &v
}

// mustParseSpec parses the given JSON-encoded inventory.DeviceUnderTest
//
// This function panic()s on errors.
func mustParseSpec(text string) *inventory.DeviceUnderTest {
	var spec inventory.DeviceUnderTest
	if err := jsonpb.Unmarshal(strings.NewReader(text), &spec); err != nil {
		panic(fmt.Sprintf("internal error - failed to parse spec: %s", err))
	}
	return &spec
}
