// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package static

import (
	"fmt"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"

	"infra/cmd/shivas/site"
	"infra/cmdsupport/cmdlib"
	ufsUtil "infra/unifiedfleet/app/util"
)

// GetStatesCmd get/list states offered by UFS.
var GetStatesCmd = &subcommands.Command{
	UsageLine: "states",
	ShortDesc: "Get all the states offered by UFS",
	LongDesc: `Get all the states offered by UFS

Example:

shivas get states`,
	CommandRun: func() subcommands.CommandRun {
		c := &getStates{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}

type getStates struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	commonFlags site.CommonFlags
}

func (c *getStates) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *getStates) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	fmt.Println(strings.Join(ufsUtil.ValidStateStr(), "\n"))
	return nil
}
