// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"

	"infra/cmd/skylab/internal/site"
	"infra/libs/skylab/inventory"
)

// ValidateJSON -- take a path and validate the json file associated with it.
var ValidateJSON = &subcommands.Command{
	UsageLine: "validate-json ...",
	ShortDesc: "validate json for a new DUT",
	LongDesc:  `validate json for a new DUT.`,
	CommandRun: func() subcommands.CommandRun {
		c := &validateJSONRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type validateJSONRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
}

func (c *validateJSONRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	for _, path := range args {
		contents, err := ioutil.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error for path (%v)\n", path)
			PrintError(a.GetErr(), err)
			return 1
		}
		text := string(contents)
		var spec inventory.DeviceUnderTest
		if err := jsonpb.Unmarshal(strings.NewReader(text), &spec); err != nil {
			fmt.Printf("BAD (%v)\n", path)
			PrintError(a.GetErr(), err)
			continue
		}
		fmt.Printf("GOOD (%v)\n", path)
	}
	return 0
}
