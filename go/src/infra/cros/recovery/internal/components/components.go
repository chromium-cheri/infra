// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package components created to initialize all execs for all components.
package components

import (
	_ "infra/cros/recovery/internal/components/cros"
	_ "infra/cros/recovery/internal/components/dut"
	_ "infra/cros/recovery/internal/components/rpm"
	_ "infra/cros/recovery/internal/components/servo"
	_ "infra/cros/recovery/internal/components/stableversion"
)
