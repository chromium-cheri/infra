// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"

	"infra/cmd/skylab/internal/inventory"
)

// Host subcommand: Interact with hosts.
var Host = &subcommands.Command{
	UsageLine: "host [HOSTS...]",
	ShortDesc: "Interact with hosts",
	LongDesc:  "Interact with hosts.",
	CommandRun: func() subcommands.CommandRun {
		c := &hostRun{}
		c.authFlags.Register(&c.Flags, auth.Options{})
		c.Flags.StringVar(&c.swarmingURL, "swarming-url", "https://chromeos-swarming.appspot.com/", "Swarming URL")
		return c
	},
}

type hostRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	swarmingURL string
}

func (c *hostRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d, err := inventory.Fetch()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %s\n", progName, err)
		return 1
	}
	fmt.Printf("%#v\n", d)
	fmt.Fprintf(os.Stderr, "Not implemented yet\n")
	return 1
}
