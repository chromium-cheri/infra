// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	tko_service "infra/appengine/cros-tko/api/tko/v1"
	"io"
	"text/tabwriter"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
)

// Prpc subcommand: try prpc connection.
var Prpc = &subcommands.Command{
	UsageLine: "prpc [-dev] [-project] [-keyval]",
	ShortDesc: "test prpc",
	LongDesc:  `test prpc`,
	CommandRun: func() subcommands.CommandRun {
		c := &prpcRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.project, "project", "cros-tko", "The project to test")
		c.Flags.Var(flag.StringSlice(&c.keyvals), "keyval", "The args for prpc call. May be specified multiple times.")
		return c
	},
}

type prpcRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	project   string
	keyvals   []string
}

func (c *prpcRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *prpcRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	hc, err := httpClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	keyvals, err := toKeyvalMap(c.keyvals)
	if err != nil {
		return err
	}
	if c.project == "crosskylabadmin" {
		tc := fleet.NewInventoryPRPCClient(&prpc.Client{
			C:       hc,
			Host:    e.AdminService,
			Options: site.DefaultPRPCOptions,
		})
		res, err := tc.ListServers(ctx, &fleet.ListServersRequest{
			Filter: &fleet.ListServersRequest_Filter{
				Role: fleet.ServerRole(fleet.ServerRole_value[keyvals["role"]]),
			},
		})
		if err != nil {
			return err
		}
		bs := res.GetServers()
		_ = printServers(a.GetOut(), bs)
	}

	if c.project == "cros-tko" {
		tc := tko_service.NewTestResultsPRPCClient(&prpc.Client{
			C:       hc,
			Host:    e.TkoService,
			Options: site.DefaultPRPCOptions,
		})
		res, err := tc.QueryByID(ctx, &tko_service.QueryByIdRequest{
			TaskId:            keyvals["task_id"],
			TaskReferenceType: keyvals["reference_type"],
		})
		if err != nil {
			return err
		}
		_ = printTestResults(a.GetOut(), res.GetResults())
	}
	return nil
}

func printServers(w io.Writer, bs []*fleet.Server) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Servers")
	fmt.Fprintln(tw, "===============================================================================")
	for _, b := range bs {
		fmt.Fprintf(tw, "%s\n", b.GetHostname())
	}
	fmt.Fprintln(tw, "===============================================================================")
	return tw.Flush()
}

func printTestResults(w io.Writer, res *tko_service.TestResultInfo) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "\nTest List")
	fmt.Fprintln(tw, "===============================================================================")
	fmt.Fprintf(tw, "Name\tBuild\tSuite\tStatus\tReason\n")
	meta := res.GetMeta()
	crosInfo := res.GetCros()
	fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", meta.GetTestName(), crosInfo.GetBuild(), crosInfo.GetSuite(), res.GetStatus(), res.GetReason())
	fmt.Fprintln(tw, "===============================================================================")
	return tw.Flush()
}
