// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"fmt"
	"sort"
	"text/tabwriter"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	"infra/libs/skylab/autotest/hostinfo"
	ufsUtil "infra/unifiedfleet/app/util"
)

// GetStableVersionCmd get stable version for given host and board/model.
var GetStableVersionCmd = &subcommands.Command{
	UsageLine: "stable-version ...",
	ShortDesc: "Get stable version used for auto-repair.",
	LongDesc:  cmdhelp.GetStableVersionText,
	CommandRun: func() subcommands.CommandRun {
		c := &getStableVersion{
			pools: []string{},
		}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.board, "board", "", "Name of the board used to get version.")
		c.Flags.StringVar(&c.model, "model", "", "Name of the model used to get version.")
		c.Flags.Var(utils.CSVString(&c.pools), "pools", "comma separated pools used to get version.")
		c.Flags.StringVar(&c.hostname, "name", "", "Hostname which used to get version.")

		return c
	},
}

type getStableVersion struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	board    string
	model    string
	pools    []string
	hostname string
}

func (c *getStableVersion) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *getStableVersion) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	err := c.validateArgs(args)
	if err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := getNamespace(&c.envFlags)
	if err != nil {
		return err
	}
	ctx = utils.SetupContext(ctx, ns)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()

	if c.commonFlags.Verbose() {
		fmt.Printf("Using CrosSkylabAdmin service: %s\n", e.AdminService)
	}

	invWithSVClient := fleet.NewInventoryPRPCClient(
		&prpc.Client{
			C:       hc,
			Host:    e.AdminService,
			Options: site.DefaultPRPCOptions,
		},
	)
	g := hostinfo.NewGetter(nil, invWithSVClient)

	if c.hostname != "" {
		sv, err := g.GetStableVersionForHostname(ctx, c.hostname)
		if err != nil && c.commonFlags.Verbose() {
			return err
		}
		fmt.Printf("Stable version for host:%s\n", c.hostname)
		printStableVersion(a, sv)
		return nil
	}
	sv, err := g.GetStableVersionForModel(ctx, c.board, c.model, c.pools)
	if err != nil && c.commonFlags.Verbose() {
		return err
	}
	printStableVersion(a, sv)
	return nil
}

func (c *getStableVersion) validateArgs(args []string) error {
	if len(args) > 0 {
		return cmdlib.NewUsageError(c.Flags, "Please use -name to provide hostname of the device.")
	}
	if c.hostname != "" {
		// We have name that should enough.
	} else if c.board == "" || c.model == "" {
		return cmdlib.NewUsageError(c.Flags, "Please provide hostname of the device or board+model.")
	}
	return nil
}

func printStableVersion(a subcommands.Application, sv map[string]string) {
	keys := make([]string, 0, len(sv))
	for k := range sv {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	tw := tabwriter.NewWriter(a.GetOut(), 0, 2, 2, ' ', 0)
	defer tw.Flush()
	for _, k := range keys {
		fmt.Fprintf(tw, "%s:\t%s\n", k, sv[k])
	}
	fmt.Fprintf(tw, "\n")
}

// getNamespace returns the namespace used to call UFS with appropriate
// validation and default behavior. It is primarily separated from the main
// function for testing purposes
func getNamespace(c *site.EnvFlags) (string, error) {
	if c == nil {
		return ufsUtil.OSNamespace, nil
	}
	return c.Namespace(site.OSLikeNamespaces, ufsUtil.OSNamespace)
}
