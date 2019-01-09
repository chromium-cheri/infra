// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/flagx"
	"infra/cmd/skylab/internal/site"
)

// ListServers subcommand: List servers.
var ListServers = &subcommands.Command{
	UsageLine: "list-servers",
	ShortDesc: "List servers",
	LongDesc:  "List servers.",
	CommandRun: func() subcommands.CommandRun {
		c := &listServersRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		roles := roleChoices()
		rolesFlat := strings.Join(roles, ", ")
		c.Flags.Var(flagx.NewChoice(&c.role, roleChoices()...), "role",
			fmt.Sprintf("Optional server role to filter by. One of: %s", rolesFlat))
		return c
	},
}

type listServersRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	role      string
}

func (r *listServersRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, "Not yet implemented.")
	return 1
}

// roleChoices returns a stable (value sorted) list of role options,
// based on the underling role proto from the fleet API.
func roleChoices() []string {
	type tuple struct {
		value int32
		name  string
	}
	choices := make([]tuple, 0, len(fleet.Server_Role_name)-1)
	for v, n := range fleet.Server_Role_name {
		if v == 0 {
			// Filter out the "Invalid" enum choice.
			continue
		}
		choices = append(choices, tuple{v, n})
	}
	sort.Slice(choices, func(i int, j int) bool {
		return choices[i].value < choices[j].value
	})

	out := make([]string, len(choices))
	for i, c := range choices {
		out[i] = c.name
	}
	return out
}
