// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"fmt"
	"regexp"
	"text/tabwriter"

	"infra/cmd/crosfleet/internal/common"
	"infra/cmd/crosfleet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/vmlab"
	"infra/vm_leaser/client"

	croscommon "infra/cros/cmd/common_lib/common"
	"infra/libs/vmlab/api"
	vmapi "infra/libs/vmlab/api"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
)

const leasesCmd = "leases"

var leases = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s [FLAGS...]", leasesCmd),
	ShortDesc: "print information on the current user's leases",
	LongDesc: `Print information on the current user's leases.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &leasesRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.printer.Register(&c.Flags)
		return c
	},
}

type leasesRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  common.EnvFlags
	printer   common.CLIPrinter
}

func (c *leasesRun) Run(a subcommands.Application, _ []string, env subcommands.Env) int {
	if err := c.innerRun(a, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *leasesRun) innerRun(a subcommands.Application, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)

	// Auth with vm_leaser to get current user email.
	vmLeaser, err := client.NewClient(ctx, client.LocalConfig())
	if err != nil {
		return err
	}
	// Convert email to label value.
	email := vmLeaser.Email
	re := regexp.MustCompile(`[^a-z0-9-]`)
	email = re.ReplaceAllString(email, "_")

	iapi, err := vmlab.NewInstanceApi(vmapi.ProviderId_GCLOUD)
	if err != nil {
		return err
	}

	vms, err := iapi.List(ctx, &vmapi.ListVmInstancesRequest{
		Config: &api.Config{
			Backend: &api.Config_GcloudBackend{
				GcloudBackend: &api.Config_GCloudBackend{
					Project:        croscommon.GceProject,
					Zone:           "*",
					InstancePrefix: "vm-",
				},
			},
		},
		TagFilters: map[string]string{
			"client":    "crosfleet",
			"leased-by": email,
		},
	})
	if err != nil {
		return err
	}

	if len(vms) == 0 {
		c.printer.WriteTextStderr("No active VM leases")
		return nil
	}

	c.printer.WriteTextStdout(fmt.Sprintf("%d active lease(s)", len(vms)))
	tw := tabwriter.NewWriter(c.printer.GetOut(), 1, 1, 2, ' ', 0)
	fmt.Fprintln(tw, "Name\tZone\tIP Address\tSSH Port\t")
	for _, vm := range vms {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t\n", vm.GetName(), vm.Config.GetGcloudBackend().GetZone(), vm.GetSsh().GetAddress(), vm.GetSsh().GetPort())
	}
	tw.Flush()

	return nil
}
