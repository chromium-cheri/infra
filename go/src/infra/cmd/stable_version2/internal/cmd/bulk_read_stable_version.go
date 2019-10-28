// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	"infra/cmd/stable_version2/internal/cmd/environment"
	"infra/cmd/stable_version2/internal/cmd/upstreamclient"
	"infra/cmd/stable_version2/internal/site"
)

type bulkReadStableVersionRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

// Run just reads the stable version from the upstream repo
func (r bulkReadStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := context.Background()
	json, err := bulkReadStableVersion(ctx, &r.authFlags, environment.Prod)
	if err != nil {
		fmt.Printf("%s\n", err)
		return 1
	}
	fmt.Printf("%s\n", json)
	return 0
}

// ReadStableVersionCommand takes no arguments and writes the entire stable version
// file to stdout
var BulkReadStableVersionCommand = &subcommands.Command{
	UsageLine: "bulk-read",
	ShortDesc: "read all stable versions",
	LongDesc:  "Read all stable versions from lab_platform/stable_version_data/stable_versions.json",
	CommandRun: func() subcommands.CommandRun {
		c := &bulkReadStableVersionRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

func bulkReadStableVersion(ctx context.Context, f *authcli.Flags, e *environment.Environment) (string, error) {
	client, err := upstreamclient.NewUpstreamClient(ctx, f, e)
	if err != nil {
		return "", errors.Annotate(err, "create gerrit/gitiles client").Err()
	}
	json, err := upstreamclient.GetPath(ctx, client, e)
	if err != nil {
		return "", errors.Annotate(err, "get contents at path").Err()
	}
	return json, nil
}
