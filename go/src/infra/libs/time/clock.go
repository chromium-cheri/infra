// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package time

import (
	"time"
)

type Clock interface {
	Now() time.Time
}

// Implementation of 'Clock' that uses system libraries.
type SystemClock struct{}

// Implements 'Clock.Now'
func (c *SystemClock) Now() time.Time {
	return time.Now()
}
