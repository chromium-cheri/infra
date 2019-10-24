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
	"infra/cmd/stable_version2/internal/cmd/upstreamclient"
	"infra/cmd/stable_version2/internal/site"
)

const readStableVersionProject = "chromiumos/infra/config"
const readStableVersionBranch = "master"
const readStableVersionPath = "lab_platform/stable_version_data/stable_versions.json"

func readStableVersion(ctx context.Context, f *authcli.Flags) (string, error) {
	client, err := upstreamclient.NewUpstreamClient(ctx, f)
	if err != nil {
		return "", errors.Annotate(err, "create gerrit/gitiles client").Err()
	}
	json, err := upstreamclient.GetPath(
		ctx,
		client,
		readStableVersionProject,
		readStableVersionBranch,
		readStableVersionPath,
	)
	if err != nil {
		return "", errors.Annotate(err, "get contents at path").Err()
	}
	return json, nil
}

type readStableVersionRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

// Run just reads the stable version from the upstream repo
func (r readStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	// TODO: validate arguments somewhat
	ctx := context.Background()
	json, err := readStableVersion(ctx, &r.authFlags)
	if err != nil {
		fmt.Printf("%s\n", err)
		return 1
	}
	fmt.Printf("%s\n", json)
	return 0
}

// ReadStableVersionCommand takes no arguments and writes the entire stable version
// file to stdout
var ReadStableVersionCommand = &subcommands.Command{
	UsageLine: "read",
	ShortDesc: "read stable version",
	LongDesc:  "read stable version",
	CommandRun: func() subcommands.CommandRun {
		c := &readStableVersionRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}
