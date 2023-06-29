// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package types

// SchedulingStrategy is the smart scheduling scheduling strategy.
type SchedulingStrategy string

const (
	// DefaultSchedulingStrategy is the legacy behavior
	DefaultSchedulingStrategy SchedulingStrategy = ""
	// SmartSchedulingSttrategy is the smart scheduling behavior.
	SmartSchedulingSttrategy SchedulingStrategy = "smart-scheduling-strategy"
)
