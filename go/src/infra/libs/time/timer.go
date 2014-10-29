// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package time

import (
	"time"
)

// A wrapper around time.Timer.
type Timer interface {
	GetC() <-chan time.Time     // Returns the underlying timer's channel, or nil if not configured.
	Reset(d time.Duration) bool // See time.Timer.
	Stop() bool                 // See time.Timer.
}

//
// GoTimer
//

// A Timer implementation that uses time.Timer.
type GoTimer struct {
	T *time.Timer // The underlying timer. Starts as nil, is initialized on Reset.
}

// Implements Timer.
func (t *GoTimer) GetC() (c <-chan time.Time) {
	if t.T != nil {
		c = t.T.C
	}
	return
}

// Implements Timer.
func (t *GoTimer) Reset(d time.Duration) bool {
	if t.T == nil {
		t.T = time.NewTimer(d)
		return false
	}
	return t.T.Reset(d)
}

// Implements Timer.
func (t *GoTimer) Stop() bool {
	if t.T == nil {
		return false
	}
	return t.T.Stop()
}

//
// TestTimer
//

// A Timer implementation that can be used for testing. The timer can be signalled by writing
// to its C channel. The channel is buffered (1) so it can be used without requiring a separate
// signalling goroutine.
type TestTimer struct {
	C chan time.Time // Underlying signal channel.
	A bool           // If true, the timer is active.
}

// Returns a new, instantiated TestTimer.
func NewTestTimer() *TestTimer {
	return &TestTimer{
		C: make(chan time.Time, 1),
	}
}

// Signals the timer.
func (t *TestTimer) Signal(tm time.Time) {
	t.C <- tm
}

// Implements Timer.
func (t *TestTimer) GetC() (c <-chan time.Time) {
	return t.C
}

// Implements Timer.
func (t *TestTimer) Reset(d time.Duration) bool {
	return t.A
}

// Implements Timer.
func (t *TestTimer) Stop() (active bool) {
	active, t.A = t.A, false
	return
}
