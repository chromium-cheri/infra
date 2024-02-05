// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"net/http"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/auth"
	"google.golang.org/api/option"
	remotebuildexecution "google.golang.org/api/remotebuildexecution/v2"

	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
)

var RBE = &subcommands.Command{
	UsageLine: "rbe",
	CommandRun: func() subcommands.CommandRun {
		c := &rbeRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

type rbeRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

// Run output the content of the recovery config file.
func (c *rbeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// innerRun executes internal logic of output file content.
func (c *rbeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)

	tr, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(auth.CloudOAuthScopes...))
	if err != nil {
		return err
	}

	httpClient := &http.Client{
		Transport: tr,
	}
	rbeService, err := remotebuildexecution.NewService(ctx, option.WithHTTPClient(httpClient))
	return errors.Annotate(err, "inner run %v", rbeService).Err()
}
