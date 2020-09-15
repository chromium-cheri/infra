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

// GetZonesCmd get/list zones offered by UFS.
var GetZonesCmd = &subcommands.Command{
	UsageLine: "zones",
	ShortDesc: "Get all the zones offered by UFS",
	LongDesc: `Get all the zones offered by UFS

Example:

shivas get zones`,
	CommandRun: func() subcommands.CommandRun {
		c := &getZones{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}

type getZones struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	commonFlags site.CommonFlags
}

func (c *getZones) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *getZones) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	zones := ufsUtil.RemoveStringEntry(ufsUtil.ValidZoneStr(), "unspecified")
	fmt.Println(strings.Join(zones, "\n"))
	return nil
}
