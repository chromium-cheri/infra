// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"

	"infra/cros/satlab/satlab/internal/site"
)

// ShivasUpdateDUT is a command that contains the arguments that "shivas update" understands.
type updateDUTFlags struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags

	// DUT specification inputs.
	hostname      string
	state         string
	ufs_namespace string
}

// RegisterUpdateShivasFlags registers the flags inherited from shivas.
func registerUpdateDutFlags(c *updateDUT) {
	c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
	c.envFlags.Register(&c.Flags)
	c.commonFlags.Register(&c.Flags)

	c.Flags.StringVar(&c.hostname, "hostname", "", "hostname of the DUT.")
	c.Flags.StringVar(&c.state, "state", "", "target state for the DUT.")
	c.Flags.StringVar(&c.ufs_namespace, "ufs_namespace", "", "UFS Namespace")
}
