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
	"io/ioutil"
)

type bulkWriteStableVersionRun struct {
	subcommands.CommandRunBase
	subject   string
	authFlags authcli.Flags
}

func bulkWriteStableVersion(ctx context.Context, f *authcli.Flags, e *environment.Environment, content string, subject string) error {
	client, err := upstreamclient.NewUpstreamClient(ctx, f, e)
	if err != nil {
		return errors.Annotate(err, "create gerrit/gitiles client").Err()
	}
	err = upstreamclient.PutPath(ctx, client, e, content, subject)
	if err != nil {
		return errors.Annotate(err, "set contents at path").Err()
	}
	return nil
}

// Run dumps the contents associated with the path positional parameter
// at the stable version location in the upstream repo.
func (w bulkWriteStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if len(args) == 0 {
		fmt.Println("args cannot be empty")
		return 1
	}
	bytes, err := ioutil.ReadFile(args[0])
	if err != nil {
		fmt.Printf("%s\n", err)
		return 1
	}
	content := string(bytes)
	ctx := context.Background()
	if err := bulkWriteStableVersion(ctx, &w.authFlags, environment.Prod, content, w.subject); err != nil {
		fmt.Printf("%s\n", err)
		return 1
	}
	return 0
}

// WriteStableVersionCommand is the command for writing a stable version
// json blob from a file
var BulkWriteStableVersionCommand = &subcommands.Command{
	UsageLine: "bulk-write",
	ShortDesc: "write all stable versions",
	LongDesc:  "Write the stable version file located at lab_platform/stable_version_data/stable_versions.json",
	CommandRun: func() subcommands.CommandRun {
		c := &bulkWriteStableVersionRun{}
		c.Flags.StringVar(
			&c.subject,
			"subject",
			"",
			"subject for commit message, please pass in a useful identifier from further up the pseudo-call stack",
		)
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}
