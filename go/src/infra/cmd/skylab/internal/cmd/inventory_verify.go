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
	UsageLine: "internal-verify-inventory",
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
	ddir, err := inventory.ReadSymlink(c.dataDir)
	if err != nil {
		return err
	}
	if _, err := os.Stat(ddir); os.IsNotExist(err) {
		return err
	}
	if err := inventory.VerifyLabInventoryLoadAndOrder(ddir); err != nil {
		return err
	}
	if err := inventory.VerifyInfraInventoryLoadAndOrder(ddir); err != nil {
		return err
	}
	fmt.Println("Skylab inventory verification passed!")
	return nil
}
