// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package site

import (
	"flag"

	"infra/libs/vmlab/api"
)

// EnvFlags controls selection of the environment: prod (default), staging, local.
type EnvFlags struct {
	env string
}

// Local is the environment for local.
var Local = api.Config_VmLeaserBackend_ENV_LOCAL

// Staging is the environment for staging.
var Staging = api.Config_VmLeaserBackend_ENV_STAGING

// Prod is the environment for prod.
var Prod = api.Config_VmLeaserBackend_ENV_PRODUCTION

// Register sets up the -env argument.
func (c *EnvFlags) Register(fl *flag.FlagSet) {
	fl.StringVar(&c.env, "env", "local", "Run in specific env. Defaults to production.")
}

// Env returns the environment.
func (c *EnvFlags) Env() api.Config_VmLeaserBackend_Environment {
	switch c.env {
	case "local":
		return Local
	case "staging":
		return Staging
	default:
		return Prod
	}
}
