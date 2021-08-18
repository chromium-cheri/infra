// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !linux

package profile

import (
	"logging"

	"github.com/pkg/profile"
)

// Register creates a handler to catch SIGUSR1 and SIGUSR2 signals to start and
// stop profiling, respectively.
func Register(options ...func(*profile.Profile)) {
	logging.Errorf("Profiling isn't supported on this platform")
}
