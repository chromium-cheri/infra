// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"os"

	"github.com/maruel/subcommands"

	"infra/libs/skylab/inventory"
)

// InternalVerifyInventory subcommand: Verify inventory.
var InternalVerifyInventory = &subcommands.Command{
	UsageLine: "internal-verify-inventory DATA_DIR",
	ShortDesc: "Verify skylab inventory.",
	LongDesc: `Verify skylab inventory.

For internal use only.`,
	CommandRun: func() subcommands.CommandRun {
		c := &internalVerifyInventory{}
		c.Flags.StringVar(&c.dataDir, "datadir", "", "Path to the directory containing skylab inventory data.")
		return c
	},
}

type internalVerifyInventory struct {
	subcommands.CommandRunBase
	dataDir string
}

func (c *internalVerifyInventory) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s internal-verify-inventory: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *internalVerifyInventory) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if _, err := os.Stat(c.dataDir); os.IsNotExist(err) {
		return err
	}
	if err := inventory.VerifyLabInventory(c.dataDir); err != nil {
		return err
	}
	if err := inventory.VerifyInfraInventory(c.dataDir); err != nil {
		return err
	}
	return nil
}
