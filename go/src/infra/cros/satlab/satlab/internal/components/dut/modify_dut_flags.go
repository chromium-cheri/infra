// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"infra/cros/satlab/satlab/internal/site"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
)

// runFlags holds the flags necessary for test execution
type modifyDUTFlags struct {
	subcommands.CommandRunBase

	name   string
	status string

	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
}

// registerRunFlags registers the test execution flags.
func registerModifyDUTFlags(c *modifyDUT) {
	c.Flags.StringVar(&c.name, "name", "", "name of dut to modify (e.g. 'satlab-XXXXXXXXX')")
	c.Flags.StringVar(&c.status, "status", "", "target status for dut")

	c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
	c.envFlags.Register(&c.Flags)
	c.commonFlags.Register(&c.Flags)
}
