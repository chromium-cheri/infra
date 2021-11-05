// Copyright 2021 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"infra/tools/migrator/internal/plugsupport"
	"io/ioutil"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
)

func cmdUpload(opts cmdBaseOptions) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "upload",
		ShortDesc: `Uploads pending changes using "git cl upload".`,
		LongDesc: `Uploads pending change using "git cl upload".

Takes the commit message from the file

Skips running upload hooks, assigned reviewers based on OWNERS files.
`,

		CommandRun: func() subcommands.CommandRun {
			ret := cmdUploadImpl{}
			ret.initFlags(cmdInitParams{
				opts:               opts,
				discoverProjectDir: true,
			})
			ret.Flags.StringVar(&ret.messageFile, "message-file", "", "File with the commit message (default: commit-message.txt).")
			ret.Flags.StringVar(&ret.reviewers, "reviewers", "", "Comma-separated list of reviewers (default: repo owners).")
			ret.Flags.StringVar(&ret.cc, "cc", "", "Comma-separate list of emails to CC (optional).")
			ret.Flags.StringVar(&ret.bug, "bug", "", "Bug reference for the commit message (optional).")
			ret.Flags.BoolVar(&ret.force, "force", false, "Initiate upload even if nothing has changed.")
			return &ret
		},
	}
}

type cmdUploadImpl struct {
	cmdBase

	messageFile string
	reviewers   string
	cc          string
	bug         string
	force       bool

	message string
}

func (r *cmdUploadImpl) positionalRange() (min, max int) { return 0, 0 }

func (r *cmdUploadImpl) validateFlags(ctx context.Context, positionals []string, env subcommands.Env) error {
	if r.messageFile == "" {
		r.messageFile = r.projectDir.DefaultCommitMessageFile()
	}
	blob, err := ioutil.ReadFile(r.messageFile)
	if err != nil {
		return errors.Annotate(err, "failed to read the commit message file").Err()
	}
	r.message = string(blob)
	return nil
}

func (r *cmdUploadImpl) execute(ctx context.Context) error {
	dump, err := plugsupport.ExecuteUpload(ctx, r.projectDir, plugsupport.UploadOptions{
		Message:   r.message,
		Reviewers: r.reviewers,
		CC:        r.cc,
		Bug:       r.bug,
		Force:     r.force,
	})
	if err != nil {
		return err
	}
	prettyPrintRepoReport(dump)
	return nil
}

func (r *cmdUploadImpl) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	return r.doContextExecute(a, r, args, env)
}
