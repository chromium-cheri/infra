// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"github.com/maruel/subcommands"

	"infra/cmd/skylab/internal/cmd/internalcmds"
)

// GetDut subcommand: Lease a DUT for developer use
var GetDut = &subcommands.Command{
	UsageLine: "get-dut HOST\n\tskylab get-dut -model MODEL",
	ShortDesc: "Get a lab DUT for temporary developer use",
	LongDesc: `Get a lab DUT for temporary developer use,

This subcommand's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		// This will not be checked for equivalence. Beware.
		twoHours := internalcmds.MaxMinutes{
			HumanReadable: "2 hours",
			Minutes:       2 * 60,
		}
		c := &internalcmds.LeaseDutRun{MaxDuration: twoHours}
		c.RegisterFlags()
		return c
	},
}
