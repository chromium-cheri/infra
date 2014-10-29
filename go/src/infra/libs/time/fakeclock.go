// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package time

import (
	"time"
)

// Implementation of the 'Clock' interface that is configurable for testing.
type FakeClock struct {
	CurrentTime time.Time // The current clock time.
}

// Implements 'Clock.Now'
func (c *FakeClock) Now() time.Time {
	return c.CurrentTime
}
