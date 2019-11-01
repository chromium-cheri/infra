// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io/ioutil"

	"infra/cmd/stable_version2/internal/site"
	"infra/libs/cros/stableversion/git"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
)

// BulkWriteCommand is the command for writing a stable version
// json blob from a file
var BulkWriteCommand = &subcommands.Command{
	UsageLine: "bulk-write",
	ShortDesc: "write all stable versions",
	LongDesc:  "Write the stable version file located at lab_platform/stable_version_data/stable_versions.cfg",
	CommandRun: func() subcommands.CommandRun {
		c := &bulkWriteRun{}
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

type bulkWriteRun struct {
	subcommands.CommandRunBase
	subject   string
	authFlags authcli.Flags
}

// Run dumps the contents associated with the path positional parameter
// at the stable version location in the upstream repo.
func (w bulkWriteRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if len(args) == 0 {
		fmt.Println("args cannot be empty")
		return 1
	}
	if errmsg, err := w.InnerRun(a, args, env); err != nil {
		if errmsg != "" {
			fmt.Fprintf(a.GetErr(), "%s\n", errmsg)
		}
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (w *bulkWriteRun) InnerRun(a subcommands.Application, args []string, env subcommands.Env) (string, error) {
	bytes, err := ioutil.ReadFile(args[0])
	if err != nil {
		return "", err
	}
	content := string(bytes)
	ctx := cli.GetContext(a, w, env)
	ctx = setupLogging(ctx)
	return bulkWrite(ctx, &w.authFlags, content, w.subject)
}

func bulkWrite(ctx context.Context, f *authcli.Flags, content string, subject string) (string, error) {
	client, err := git.NewClient(ctx, f, gerritHost, gitilesHost, project, branch)
	if err != nil {
		return "", errors.Annotate(err, "create gerrit/gitiles client").Err()
	}
	msg, err := client.PutFile(ctx, filePath, content, subject)
	if err != nil {
		return "", errors.Annotate(err, "set contents at path").Err()
	}
	return msg, nil
}
