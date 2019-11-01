// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"

	"infra/cmd/stable_version2/internal/site"
	"infra/libs/cros/stableversion/git"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
)

// BulkReadCommand takes no arguments and writes the entire stable version
// file to stdout
var BulkReadCommand = &subcommands.Command{
	UsageLine: "bulk-read",
	ShortDesc: "read all stable versions",
	LongDesc:  "Read all stable versions from https://chrome-internal.googlesource.com/chromeos/infra/config/+/refs/heads/master/lab_platform/stable_version_data/stable_versions.cfg",
	CommandRun: func() subcommands.CommandRun {
		c := &bulkReadRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

type bulkReadRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

// Run just reads the stable version from the upstream repo
func (r *bulkReadRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	err := r.InnerRun(a, args, env)
	if err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
	}
	return 0
}

func (r *bulkReadRun) InnerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, r, env)
	ctx = setupLogging(ctx)
	f := &r.authFlags
	gitC, err := git.NewClient(ctx, f, gerritHost, gitilesHost, project, branch)
	if err != nil {
		return err
	}

	json, err := bulkRead(ctx, gitC)
	if err != nil {
		return err
	}
	fmt.Fprintf(a.GetOut(), "%s\n", json)
	return nil
}

func bulkRead(ctx context.Context, gitC *git.Client) (string, error) {
	json, err := gitC.GetFile(ctx, filePath)
	if err != nil {
		return "", errors.Annotate(err, "get contents at path").Err()
	}
	return json, nil
}
