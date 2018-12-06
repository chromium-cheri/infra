// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bufio"
	"context"
	"fmt"
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
	"os"
	"strings"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
)

// EnsurePoolHealthy subcommand: Balance DUT pools
var EnsurePoolHealthy = &subcommands.Command{
	UsageLine: "ensure-pool-healthy [-dryrun] [-s spare] target model [model...]",
	ShortDesc: "Ensure DUT pool is healthy",
	LongDesc: `
Ensure that given models' target pool contains healthy DUTs.
If needed, swap in healthy DUTs from spare pool.`,
	CommandRun: func() subcommands.CommandRun {
		eph := &ensurePoolHealthyRun{}
		eph.authFlags.RegisterScopesFlag = true
		eph.authFlags.Register(&eph.Flags, WithGerritScope(site.DefaultAuthOptions))
		eph.envFlags.Register(&eph.Flags)

		eph.Flags.BoolVar(&eph.dryrun, "dryrun", false, "Dryrun mode -- do not commit inventory changes")
		eph.Flags.StringVar(&eph.spare, "spare", "DUT_POOL_SUITES", "DUT pool to swap in healthy DUTs from")
		return eph
	},
}

type ensurePoolHealthyRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	dryrun bool
	spare  string
}

type posArgs struct {
	Models []string
	Target string
}

func (eph *ensurePoolHealthyRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	pa, err := eph.parseArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n\n", err)
		eph.Flags.Usage()
		return 1
	}

	if err := eph.innerRun(a, pa, env); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		return 1
	}
	return 0
}

func (eph *ensurePoolHealthyRun) innerRun(a subcommands.Application, pa *posArgs, env subcommands.Env) error {
	ctx := cli.GetContext(a, eph, env)
	hc, err := httpClient(ctx, &eph.authFlags)
	if err != nil {
		return err
	}
	e := eph.envFlags.Env()

	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	if eph.dryrun {
		fmt.Printf("DRYRUN: These changes are recommendations. Rerun without dryrun to apply changes.\n")
	}
	for _, m := range pa.Models {
		if err := eph.ensurePoolForModel(ctx, ic, pa.Target, m); err != nil {
			return err
		}
	}
	return nil
}

func (eph *ensurePoolHealthyRun) ensurePoolForModel(ctx context.Context, ic fleet.InventoryClient, target, model string) error {
	fmt.Printf("### Model: %s, Target: %s, Spare: %s\n", model, target, eph.spare)
	res, err := ic.EnsurePoolHealthy(
		ctx,
		&fleet.EnsurePoolHealthyRequest{
			DutSelector: &fleet.DutSelector{Model: model},
			TargetPool:  target,
			SparePool:   eph.spare,
		},
	)
	if err != nil {
		return errors.Annotate(err, "ensure pool for %s", model).Err()
	}
	eph.printEnsurePoolHealthyResult(res)
	return nil
}

func (eph *ensurePoolHealthyRun) printEnsurePoolHealthyResult(res *fleet.EnsurePoolHealthyResponse) {
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	tp := res.GetTargetPoolStatus()
	fmt.Fprintf(w, "New target pool status: %d/%d healthy\n", tp.HealthyCount, tp.Size)
	sp := res.GetSparePoolStatus()
	fmt.Fprintf(w, "New spare pool status: %d/%d healthy\n", sp.HealthyCount, sp.Size)
	if len(res.GetChanges()) > 0 {
		fmt.Fprintf(w, "\n")
		fmt.Fprintf(w, "Inventory changes:\n")
		for _, c := range res.GetChanges() {
			fmt.Fprintf(w, "  %s: %s --> %s\n", c.DutId, c.OldPool, c.NewPool)
		}
	}
	if len(res.GetFailures()) > 0 {
		fs := make([]string, 0, len(res.Failures))
		for _, f := range res.Failures {
			fs = append(fs, f.String())
		}
		fmt.Fprintf(w, "\n")
		fmt.Fprintf(w, "Failures encountered: %s", strings.Join(fs, ","))
	}
	if res.GetUrl() != "" {
		fmt.Fprintf(w, "\n")
		fmt.Fprintf(w, "Inventory changes commited at: %s\n", res.GetUrl())
	}
	fmt.Fprintf(w, "\n")
}

func (*ensurePoolHealthyRun) parseArgs(args []string) (*posArgs, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("want at least 2 arguments, have %d", len(args))
	}
	return &posArgs{
		Target: args[0],
		Models: args[1:],
	}, nil
}
