// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

// NewSchedulableLabels returns a new zero value instance of SchedulableLabels.
func NewSchedulableLabels() *SchedulableLabels {
	return &SchedulableLabels{
		Capabilities:      &HardwareCapabilities{},
		Peripherals:       &Peripherals{},
		TestCoverageHints: &TestCoverageHints{},
	}
}
