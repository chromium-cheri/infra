// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"github.com/maruel/subcommands"

	"infra/cros/fleetcost/internal/site"
)

var PingUFSCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "pingufs [options...]",
	ShortDesc: "ping ufs via a fleet cost instance",
	LongDesc:  "Ping ufs via a fleet cost instance",
	CommandRun: func() subcommands.CommandRun {
		c := &pingCommand{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.authFlags.RegisterIDTokenFlags(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}
