// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
	"infra/cmd/skylab/internal/userinput"
	"infra/libs/skylab/inventory"
)

// UpdateDut subcommand: update and redeploy an existing DUT.
var UpdateDut = &subcommands.Command{
	UsageLine: "update-dut [-new-specs-file SPECS_PATH] [-install-os] [-install-firmware] [-skip-image-download] [-orphan] HOSTNAME",
	ShortDesc: "update an existing DUT",
	LongDesc: `Update existing DUT's inventory information.

A repair task to validate DUT deployment is triggered after DUT update. See
flags to run costlier DUT preparation steps.

By default, this subcommand opens up your favourite text editor to enter the
new specs for the DUT requested. Use -new-specs-file to run non-interactively.`,
	CommandRun: func() subcommands.CommandRun {
		c := &updateDutRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.newSpecsFile, "new-specs-file", "",
			`Path to a file containing updated DUT inventory specification.
This file must contain one inventory.DeviceUnderTest JSON-encoded protobuf
message.

The JSON-encoding for protobuf messages is described at
https://developers.google.com/protocol-buffers/docs/proto3#json

The protobuf definition of inventory.DeviceUnderTest is part of
https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/src/infra/
    libs/skylab/inventory/device.proto`)
		c.Flags.BoolVar(&c.orphan, "orphan", false, "Do not wait for the deployment task to complete.")

		c.Flags.BoolVar(&c.installOS, "install-os", false, "(not implemented yet) Force DUT OS re-install.")
		c.Flags.BoolVar(&c.installFirmware, "install-firmware", false, "(not implemented yet) Force DUT firmware re-install.")
		c.Flags.BoolVar(&c.skipImageDownload, "skip-image-download", false, `Some DUT preparation steps require downloading OS image onto an external drive
connected to the DUT. This flag disables the download, instead using whatever
image is already downloaded onto the external drive.`)
		return c
	},
}

type updateDutRun struct {
	subcommands.CommandRunBase
	authFlags    authcli.Flags
	envFlags     envFlags
	newSpecsFile string
	orphan       bool

	installOS         bool
	installFirmware   bool
	skipImageDownload bool
}

// Run implements the subcommands.CommandRun interface.
func (c *updateDutRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *updateDutRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return NewUsageError(c.Flags, "want exactly one DUT to update, got %d", len(args))
	}
	hostname := args[0]

	ctx := cli.GetContext(a, c, env)
	hc, err := httpClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	oldSpecs, err := getOldDeviceSpecs(ctx, ic, hostname)
	if err != nil {
		return err
	}

	var newSpecs *inventory.CommonDeviceSpecs
	if c.newSpecsFile == "" {
		s := &userinput.Session{}
		if newSpecs, err = s.GetDeviceSpecs(oldSpecs, ""); err != nil {
			return err
		}
	} else {
		if newSpecs, err = c.parseSpecsFile(); err != nil {
			return err
		}
	}

	deploymentID, err := triggerRedeploy(ctx, ic, oldSpecs, newSpecs)
	if err != nil {
		return err
	}
	return c.reportDeploymentStatus(ctx, a.GetOut(), ic, deploymentID)
}

const deployStatusCheckDelay = 30 * time.Second

// reportDeploymentStatus reports the deployment status to the user.
//
// If user requested it, this function waits for the deployment task to
// complete and reports the final status after task completion.
func (c *updateDutRun) reportDeploymentStatus(ctx context.Context, w io.Writer, ic fleet.InventoryClient, deploymentID string) error {
	var ds *fleet.GetDeploymentStatusResponse
	var err error

	if ds, err = getDeploymentStatus(ctx, ic, deploymentID); err != nil {
		return errors.Annotate(err, "report deployment status").Err()
	}
	if err := printDeploymentStatus(w, deploymentID, ds); err != nil {
		return errors.Annotate(err, "report deployment status").Err()
	}

	for !c.orphan && !isStatusFinal(ds.GetStatus()) {
		fmt.Fprintln(w, "")
		fmt.Fprintf(w, "Checking again in %s...\n", deployStatusCheckDelay)
		time.Sleep(deployStatusCheckDelay)
		if ds, err = getDeploymentStatus(ctx, ic, deploymentID); err != nil {
			return errors.Annotate(err, "report deployment status").Err()
		}
		fmt.Fprintf(w, "Current status: %s", ds.GetStatus().String())
	}

	if ds.GetStatus() != fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_SUCCEEDED {
		return errors.Reason("Deployment failed. Final status: %s", ds.GetStatus().String()).Err()
	}
	fmt.Fprintln(w, "Deployment successful!")
	return nil
}

// parseSpecsFile parses device specs from the user provided file.
func (c *updateDutRun) parseSpecsFile() (*inventory.CommonDeviceSpecs, error) {
	text, err := ioutil.ReadFile(c.newSpecsFile)
	if err != nil {
		return nil, errors.Annotate(err, "parse specs file").Err()
	}
	var specs inventory.CommonDeviceSpecs
	err = jsonpb.Unmarshal(strings.NewReader(string(text)), &specs)
	return &specs, err
}

// triggerRedeploy kicks off a RedeployDut attempt via crosskylabadmin.
func triggerRedeploy(ctx context.Context, ic fleet.InventoryClient, oldSpecs, newSpecs *inventory.CommonDeviceSpecs) (string, error) {
	serializedOldSpecs, err := proto.Marshal(oldSpecs)
	if err != nil {
		return "", errors.Annotate(err, "trigger redeploy").Err()
	}
	serializedNewSpecs, err := proto.Marshal(newSpecs)
	if err != nil {
		return "", errors.Annotate(err, "trigger redeploy").Err()
	}

	resp, err := ic.RedeployDut(ctx, &fleet.RedeployDutRequest{
		OldSpecs: serializedOldSpecs,
		NewSpecs: serializedNewSpecs,
	})
	if err != nil {
		return "", errors.Annotate(err, "trigger redeploy").Err()
	}
	return resp.GetDeploymentId(), nil
}

// getDeploymentStatus gets the latest deployment status for a deploymentID
// from crosskylabadmin.
func getDeploymentStatus(ctx context.Context, ic fleet.InventoryClient, deploymentID string) (*fleet.GetDeploymentStatusResponse, error) {
	return ic.GetDeploymentStatus(ctx, &fleet.GetDeploymentStatusRequest{
		DeploymentId: deploymentID,
	})
}

// getOldDeviceSpecs gets the current device specs for hostname from
// crosskylabadmin.
func getOldDeviceSpecs(ctx context.Context, ic fleet.InventoryClient, hostname string) (*inventory.CommonDeviceSpecs, error) {
	oldDut, err := getDutInfo(ctx, ic, hostname)
	if err != nil {
		return nil, errors.Annotate(err, "get old specs").Err()
	}
	return oldDut.GetCommon(), nil
}

func printDeploymentStatus(w io.Writer, deploymentID string, ds *fleet.GetDeploymentStatusResponse) (err error) {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	defer func() {
		err = tw.Flush()
	}()

	fmt.Fprintf(tw, "Deployment ID:\t%s\n", deploymentID)
	fmt.Fprintf(tw, "Status:\t%s\n", ds.GetStatus())
	fmt.Fprintf(tw, "Inventory change URL:\t%s\n", ds.GetChangeUrl())
	fmt.Fprintf(tw, "Deploy task URL:\t%s\n", ds.GetTaskUrl())
	return nil
}

func isStatusFinal(s fleet.GetDeploymentStatusResponse_Status) bool {
	return s != fleet.GetDeploymentStatusResponse_DUT_DEPLOYMENT_STATUS_IN_PROGRESS
}
