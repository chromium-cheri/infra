// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// CrosLightweightVerifierConfig is a lighweight verifier action for
// CrOS devices only.
func CrosLightweightVerifierConfig() *Configuration {
	baseCfg := CrosRepairConfig()
	cfg, err := RemoveRecoveries(baseCfg)
	if err == nil {
		return cfg
	}
	return ConfigDryRun()
}
