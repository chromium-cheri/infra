// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

type DelayBehavior interface {
	// Delay produces a time.Sleep event
	// and should internally handle any increments
	// to the delay afterwards.
	Delay()
}

// Retry attempts to run the provided function n (tries) times.
// Uses provided DelayBehavior to handle incrementing delays between retries.
func Retry[T any](ctx context.Context, logName string, tries int, delayer DelayBehavior, f func() (T, error)) (out T, err error) {
	for i := 0; i < tries; i++ {
		if i > 0 {
			delayer.Delay()
		}

		logging.Infof(ctx, "%s attempt (%d/%d)", logName, i+1, tries)
		out, err = f()
		if err == nil {
			return
		}
		logging.Infof(ctx, "%s attempt (%d/%d) produced error: %s", logName, i+1, tries, err)
	}

	return out, errors.Annotate(err, "%s failed to run after %d tries", logName, tries).Err()
}

// DoubleUpDelay performs an exponential back off delay.
// Each instance of Delay() called doubles the previous time delay.
// Last delay is equal to initialDelay ^ retries.
type DoubleUpDelay struct {
	DelayBehavior
	delay time.Duration
}

func (delay *DoubleUpDelay) Delay() {
	time.Sleep(delay.delay)
	delay.delay *= 2
}

// Helper function for testing purposes.
func (delay *DoubleUpDelay) GetDelay() time.Duration {
	return delay.delay
}

// NewDoubleUpDelay produces a DelayBehavior using doubling time delays.
func NewDoubleUpDelay(initialDelayDuration time.Duration) DelayBehavior {
	return &DoubleUpDelay{
		delay: initialDelayDuration,
	}
}
