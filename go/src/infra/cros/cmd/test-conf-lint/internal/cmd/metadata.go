// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"

	"infra/cmdsupport/cmdlib"
)

// ValidateMetadata subcommand: Validate test metadata.
var ValidateMetadata = &subcommands.Command{
	UsageLine: "metadata [FLAGS...] INPUT_FILE",
	ShortDesc: "Validate Chrome OS test metadata.",
	LongDesc:  `TODO FIXME`,
	CommandRun: func() subcommands.CommandRun {
		c := &validateMetadataRun{}
		c.Flags.BoolVar(&c.json, "json", false, "Parse intput file as JSON... FIXME")
		c.Flags.StringVar(&c.supportLevel, "support-level", "current", "FIXME, what support level to validate to.")
		return c
	},
}

type validateMetadataRun struct {
	subcommands.CommandRunBase
	json         bool
	supportLevel string
}

// Run implements the subcommands.CommandRun interface.
func (c *validateMetadataRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *validateMetadataRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	return errors.Reason("not implemented").Err()
}
