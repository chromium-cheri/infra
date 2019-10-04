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

// ValidateNewDutJSON -- take a path and validate the json file associated with it.
var ValidateNewDutJSON = &subcommands.Command{
	UsageLine: "validate-new-dut-json <path>...",
	ShortDesc: "validate json for a new DUT",
	LongDesc:  `validate json for a new DUT.`,
	CommandRun: func() subcommands.CommandRun {
		c := &validateNewDutJSONRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type validateNewDutJSONRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
}

func (c *validateNewDutJSONRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	malformedTally := 0
	for _, path := range args {
		contents, err := ioutil.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error validating (%s)\n", path)
			PrintError(a.GetErr(), err)
			return 1
		}
		text := string(contents)
		var spec inventory.DeviceUnderTest
		if err := jsonpb.Unmarshal(strings.NewReader(text), &spec); err != nil {
			fmt.Printf("BAD  (%s)\n", path)
			PrintError(a.GetErr(), err)
			malformedTally += 1
			continue
		}
		fmt.Printf("GOOD (%s)\n", path)
	}
	if malformedTally > 0 {
		return 2
	}
	return 0
}
