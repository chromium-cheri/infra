// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cli

import (
	"context"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"

	"infra/tools/dirmd"
	dirmdpb "infra/tools/dirmd/proto"
)

func cmdCompute() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `compute DIR1 [DIR2...]`,
		ShortDesc: "compute metadata for the given target directories",
		LongDesc: text.Doc(`
			Compute metadata only for the given target directories, non-recursively.
			This is a shortcut for "dirmd read -form computed-non-recursive".
			Read more in "dirmd read -help".
		`),
		CommandRun: func() subcommands.CommandRun {
			r := &computeRun{}
			r.RegisterOutputFlag()

			// TODO(nodir): remove when all usages are gone.
			r.Flags.String("root", "", "Deprecated, ignored")
			return r
		},
	}
}

type computeRun struct {
	baseCommandRun
}

func (r *computeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, r, env)
	return r.done(ctx, r.run(ctx, args))
}

func (r *computeRun) run(ctx context.Context, dirs []string) error {
	mapping, err := dirmd.ReadMapping(ctx, dirmdpb.MappingForm_COMPUTED_NON_RECURSIVE, dirs...)
	if err != nil {
		return err
	}
	return r.writeMapping(mapping)
}
