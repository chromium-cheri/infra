// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"

	"infra/libs/skylab/inventory"
)

// InternalVerifyInventory subcommand: Verify inventory.
var InternalVerifyInventory = &subcommands.Command{
	UsageLine: "internal-verify-inventory [-inv-type TYPE,...] DATA_DIR",
	ShortDesc: "Verify skylab inventory.",
	LongDesc: `Verify skylab inventory.

For internal use only.`,
	CommandRun: func() subcommands.CommandRun {
		c := &internalVerifyInventory{}
		usage := fmt.Sprintf("Comma-seperated list of inventory type to verify."+
			" The type can be %s (case insensitive).", getAllInventoryTypeNames())
		c.Flags.Var(&c.typeToVerify, "inv-type", usage)
		return c
	},
}

type inventoryTypes uint

const (
	inventoryTypeLab inventoryTypes = 1 << iota
	inventoryTypeInfra
)

const allInventoryTypes = inventoryTypeLab | inventoryTypeInfra

var inventoryTypeNameDict = map[string]inventoryTypes{
	"LAB":   inventoryTypeLab,
	"INFRA": inventoryTypeInfra,
}

func getAllInventoryTypeNames() string {
	keys := make([]string, 0, len(inventoryTypeNameDict))
	for k := range inventoryTypeNameDict {
		keys = append(keys, k)
	}
	return strings.Join(keys, ", ")
}

func (i *inventoryTypes) String() string {
	// This interface is for diagnose only, so just printing the hex value
	// is OK.
	return fmt.Sprintf("%#x", *i)
}

func (i *inventoryTypes) Set(value string) error {
	if *i != 0 {
		return errors.New("flag has been set")
	}
	for _, t := range strings.Split(value, ",") {
		t = strings.ToUpper(t)
		if v, ok := inventoryTypeNameDict[t]; ok {
			*i |= v
		} else {
			return errors.New(fmt.Sprintf("unsupported inventory type: %s", t))
		}
	}
	return nil
}

type internalVerifyInventory struct {
	subcommands.CommandRunBase
	typeToVerify inventoryTypes
}

func (c *internalVerifyInventory) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), errors.Annotate(err, "internal-verify-inventory").Err())
		return 1
	}
	return 0
}

func (c *internalVerifyInventory) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if narg := c.Flags.NArg(); narg != 1 {
		return NewUsageError(c.Flags, "want 1 positional argument, have %d", narg)
	}
	ddir := c.Flags.Arg(0)
	if _, err := os.Stat(ddir); os.IsNotExist(err) {
		return err
	}

	if c.typeToVerify == 0 {
		c.typeToVerify = allInventoryTypes
	}
	var resultErrors []error
	if c.typeToVerify&inventoryTypeLab > 0 {
		if err := inventory.VerifyLabInventory(ddir); err != nil {
			resultErrors = append(resultErrors, err)
		}
	}
	if c.typeToVerify&inventoryTypeInfra > 0 {
		if err := inventory.VerifyInfraInventory(ddir); err != nil {
			resultErrors = append(resultErrors, err)
		}
	}
	if l := len(resultErrors); l == 1 {
		return resultErrors[0]
	} else if l == 2 {
		return errors.New(resultErrors[0].Error() + resultErrors[1].Error())
	}
	return nil
}
