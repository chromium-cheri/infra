// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	lucigs "go.chromium.org/luci/common/gcloud/gs"

	"infra/cros/cmd/paris-uploader/site"
	skylabgs "infra/libs/skylab/gs"
)

var UploadCmd = &subcommands.Command{
	UsageLine: `upload`,
	ShortDesc: `Upload a folder to Google Storage`,
	CommandRun: func() subcommands.CommandRun {
		r := &uploadCmdRun{}
		r.authFlags.Register(&r.Flags, site.DefaultAuthOptions)

		r.Flags.StringVar(&c.path, "path", "", "local path")
		r.Flags.StringVar(&c.gs, "gs", "", "gs path")

		return r
	},
}

type uploadCmdRun struct {
	subcommands.CommandRunBase

	authFlags authcli.Flags

	path string
	gs   string
}

func (c *uploadCmdRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *uploadCmdRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	authOpts, err := c.authFlags.Options()
	if err != nil {
		return errors.Annotate(err, "upload").Err()
	}
	authenticator := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts)
	roundTripper, err := authenticator.Transport()
	if err != nil {
		return errors.Annotate(err, "upload").Err()
	}
	gsClient, err := lucigs.NewProdClient(ctx, roundTripper)
	if err != nil {
		return errors.Annotate(err, "upload").Err()
	}
	dirWriter := skylabgs.NewDirWriter(gsClient, 20)
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	if err := dirWriter.WriteDir(timeoutCtx, c.path, c.gs); err != nil {
		return errors.Annotate(err, "upload").Err()
	}
	return nil
}
