// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package environment describes environment variables that are used by the
// cros_test_platform binary.
package environment

import (
	"github.com/maruel/subcommands"
)

const (
	SWARMING_SERVER    = "SWARMING_SERVER"
	SWARMING_AUTH_JSON = "SWARMING_AUTH_JSON"
)

// EnvVars is the set of environment variables used by cros_test_platform.
var EnvVars = map[string]subcommands.EnvVarDefinition{
	"SWARMING_SERVER":    {ShortDesc: "Swarming server in which to create child skylab tasks."},
	"SWARMING_AUTH_JSON": {ShortDesc: "Path to swarming auth json credentials."},
}
