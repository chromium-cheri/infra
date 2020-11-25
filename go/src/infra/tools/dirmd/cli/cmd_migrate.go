// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cli

import (
	"context"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/sync/parallel"

	"infra/tools/dirmd"
)

func cmdMigrate() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: `migrate TARGET1 [TARGET2...]`,
		ShortDesc: "migrate metadata in the given targets",
		LongDesc: text.Doc(`
			Migrate metadata in the given targets.

			Move metadata in the given targets from OWNERS files to DIR_METADATA files.
		`),
		CommandRun: func() subcommands.CommandRun {
			return &migrateRun{}
		},
	}
}

type migrateRun struct {
	baseCommandRun
}

func (r *migrateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, r, env)
	return r.done(ctx, r.run(ctx, args))
}

func (r *migrateRun) run(ctx context.Context, targets []string) error {
	return parallel.WorkPool(16, func(workC chan<- func() error) {
		for _, target := range targets {
			workC <- func() error {
				return dirmd.MigrateMetadata(target)
			}
		}
	})
}
