// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package schedulers

import "infra/cros/cmd/common_lib/interfaces"

// All supported scheduler types.
const (
	// For testing purposes only
	UnsupportedSchedulerType interfaces.SchedulerType = "UnsupportedScheduler"

	DirectBBSchedulerType interfaces.SchedulerType = "DirectBBScheduler"
)
