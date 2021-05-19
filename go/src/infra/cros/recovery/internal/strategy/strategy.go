// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package strategy

import (
	"infra/cros/recovery/internal/action"
)

// Strategy presents the core or recovery flow which execute all action to verify/recover target resources.
type Strategy struct {
	// List of required verifiers for strategy. To be successfull all actions has to pass.
	actions []string
	// Cache of the result of actions.
	verifyCache map[string]*action.Result
}

// Run executes Strategy process.
func (a *Strategy) Run() error {
	return nil
}
