// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package meta

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
)

var GetNamespace = &subcommands.Command{
	UsageLine: "get-namespace",
	ShortDesc: "print the namespace",
	LongDesc:  `Print the namespace.`,
	CommandRun: func() subcommands.CommandRun {
		c := &getNamespaceRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

type getNamespaceRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

func (c *getNamespaceRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *getNamespaceRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	namespaces := utils.GetActiveNamespace(ctx)
	b, err := json.MarshalIndent(namespaces, "", "    ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(a.GetOut(), "%s\n", b)
	return err
}
