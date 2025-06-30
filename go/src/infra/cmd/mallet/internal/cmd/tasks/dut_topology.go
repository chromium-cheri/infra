// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"

	"github.com/maruel/subcommands"
	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/mallet/internal/site"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	"go.chromium.org/infra/cros/cmd/labservice/internal/ufs"
	"go.chromium.org/infra/cros/cmd/labservice/internal/ufs/cache"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// DutTopology runs GetDutTopology from a local labservice instance.
var DutTopology = &subcommands.Command{
	UsageLine: "dut-topology <dut-name>",
	ShortDesc: "get DUT topology from a local labservice",
	LongDesc:  "Start a local labservice instance, call GetDutTopology, and print the response as JSON.",
	CommandRun: func() subcommands.CommandRun {
		c := &dutTopologyRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.serviceAccountPath, "service-account", "",
			fmt.Sprintf("Path to JSON file with service account credentials to use. Or specify %q to use GCE's default service account.", auth.GCEServiceAccount))
		return c
	},
}

type dutTopologyRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	serviceAccountPath string
}

func (c *dutTopologyRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *dutTopologyRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return cmdlib.NewUsageError(c.Flags, "exactly one dut-name must be provided")
	}
	dutName := args[0]
	ctx := cli.GetContext(a, c, env)

	hc, err := buildbucket.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "internal run").Err()
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    c.envFlags.Env().UFSService,
		Options: site.UFSPRPCOptions,
	})

	preferredCachingServices := []string{}
	l := cache.NewLocator()
	l.SetPreferredServices(preferredCachingServices)
	inv := ufs.NewInventory(ic, l)
	dt, err := inv.GetDutTopology(ctx, dutName)
	if err != nil {
		// GetDutTopology adds the gRPC status.
		return err
	}
	b, err := protojson.MarshalOptions{Indent: "  ", EmitUnpopulated: true}.Marshal(dt)
	if err != nil {
		return errors.Fmt("failed to marshal response to JSON: %w", err)
	}

	fmt.Fprintln(a.GetOut(), string(b))

	return nil
}
