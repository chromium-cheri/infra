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
	"io/ioutil"
)

const writeStableVersionProject = readStableVersionProject
const writeStableVersionBranch = readStableVersionBranch
const writeStableVersionPath = readStableVersionPath

type writeStableVersionRun struct {
	subcommands.CommandRunBase
	subject   string
	authFlags authcli.Flags
}

func writeStableVersion(ctx context.Context, f *authcli.Flags, content string, subject string) error {
	client, err := upstreamclient.NewUpstreamClient(ctx, f)
	if err != nil {
		return errors.Annotate(err, "create gerrit/gitiles client").Err()
	}
	err = upstreamclient.PutPath(
		ctx,
		client,
		writeStableVersionProject,
		writeStableVersionBranch,
		writeStableVersionPath,
		content,
		subject,
	)
	if err != nil {
		return errors.Annotate(err, "set contents at path").Err()
	}
	return nil
}

// Run dumps the contents associated with the path positional parameter
// at the stable version location in the upstream repo.
func (w writeStableVersionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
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
	if err := writeStableVersion(ctx, &w.authFlags, content, w.subject); err != nil {
		fmt.Printf("%s\n", err)
		return 1
	}
	return 0
}

// WriteStableVersionCommand is the command for writing a stable version
// json blob from a file
var WriteStableVersionCommand = &subcommands.Command{
	UsageLine: "write",
	ShortDesc: "write stable version",
	LongDesc:  "write stable version",
	CommandRun: func() subcommands.CommandRun {
		c := &writeStableVersionRun{}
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
