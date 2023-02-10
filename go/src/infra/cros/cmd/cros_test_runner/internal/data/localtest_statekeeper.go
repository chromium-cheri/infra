// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package data

import (
	"infra/cros/cmd/cros_test_runner/internal/interfaces"
)

// HwTestStateKeeper represents all the data hw test execution flow requires.
type LocalTestStateKeeper struct {
	interfaces.StateKeeper
	HwTestStateKeeper

	SshTunnelPort        uint16
	SshReverseTunnelPort uint16
}
