// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"infra/libs/skylab/inventory"
	"os"

	"github.com/maruel/subcommands"
)

// DoublePool implements the migrate subcommand.
var DoublePool = &subcommands.Command{
	UsageLine: "doublepool -root DATA_DIR HOSTNAME [HOSTNAME...]",
	ShortDesc: "doublepool DUTs from Autotest to Skylab",
	LongDesc:  `you know it`,
	CommandRun: func() subcommands.CommandRun {
		c := &doublePool{}
		c.Flags.StringVar(&c.rootDir, "root", "", "root `directory` of the inventory checkout")
		return c
	},
}

type doublePool struct {
	subcommands.CommandRunBase
	rootDir string
}

func (c *doublePool) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		return 1
	}
	return 0
}

func (c *doublePool) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.rootDir == "" {
		return errors.New("-root is required")
	}

	labs, err := loadAllLabsData(c.rootDir)
	if err != nil {
		return err
	}

	models := []string{"caroline", "eve", "grunt", "kevin", "peach_pit", "peppy", "samus", "tricky", "veyron_minnie"}
	whitelisted := make(map[string]bool)
	for _, m := range models {
		whitelisted[m] = true
	}
	for _, d := range labs.Skylab.GetDuts() {
		l := d.GetCommon().GetLabels()
		if !whitelisted[l.GetModel()] {
			continue
		}
		if containsPool(inventory.SchedulableLabels_DUT_POOL_BVT, l.GetCriticalPools()) &&
			containsPool(inventory.SchedulableLabels_DUT_POOL_QUOTA, l.GetCriticalPools()) {
			l.CriticalPools = dropPool(inventory.SchedulableLabels_DUT_POOL_BVT, l.CriticalPools)
		}
	}

	return writeSkylabLabData(c.rootDir, labs)
}

func containsPool(q inventory.SchedulableLabels_DUTPool, ps []inventory.SchedulableLabels_DUTPool) bool {
	for _, p := range ps {
		if p == q {
			return true
		}
	}
	return false
}

func dropPool(q inventory.SchedulableLabels_DUTPool, ps []inventory.SchedulableLabels_DUTPool) []inventory.SchedulableLabels_DUTPool {
	rs := make([]inventory.SchedulableLabels_DUTPool, 0, len(ps))
	for _, p := range ps {
		if p != q {
			rs = append(rs, p)
		}
	}
	return rs
}
