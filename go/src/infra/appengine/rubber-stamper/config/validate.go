// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"path"

	"go.chromium.org/luci/config/validation"
)

func validateConfig(c *validation.Context, cfg *Config) {
	for key, hostConfig := range cfg.HostConfigs {
		c.Enter("host_config %s", key)
		validateHostConfig(c, hostConfig)
		c.Exit()
	}
}

func validateHostConfig(c *validation.Context, hostConfig *HostConfig) {
	c.Enter("benign_file_pattern")
	validateBenignFilePattern(c, hostConfig.BenignFilePattern)
	c.Exit()
}

func validateBenignFilePattern(c *validation.Context, benignFilePattern *BenignFilePattern) {
	m := benignFilePattern.FileExtensionMap
	for ext, paths := range m {
		if ext != path.Ext(ext) {
			c.Errorf("invalid file extenstion %s", ext)
		}

		for _, p := range paths.Paths {
			_, err := path.Match(p, "test")
			if err != nil {
				c.Errorf("invalid path %s: %s", p, err)
			}

			pExt := path.Ext(p)
			if pExt != "" && ext != pExt {
				c.Errorf("invalid path %s under file extension %s: %s has file extension %s", p, ext, p, pExt)
			}
		}
	}
}
