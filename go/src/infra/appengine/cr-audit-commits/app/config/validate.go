// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"go.chromium.org/luci/config/validation"
)

func validateConfig(c *validation.Context, cfg *Config) {
	validateRefConfigs(c, cfg.RefConfigs)
}

func validateRefConfigs(c *validation.Context, RefConfigs map[string]*RefConfig) {
	// TODO: validate RefConfigs
}
