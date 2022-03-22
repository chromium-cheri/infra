// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package timeout

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// TestStrictlyWithDeadline_SmokeTest examines the deadline that we get back
// from changing the deadline of a context.Background() context.
func TestStrictlyWithDeadline_SmokeTest(t *testing.T) {
	t.Parallel()

	// We're setting a time ten thousand hours in the future so
	// that the deadline definitely hasn't passed when we run the program.
	// 10000 hours should insulate us from almost any kind of time skew
	// or time shenanigans.
	nearFuture := time.Now().Add(10000 * time.Hour)

	ctx := context.Background()
	_, ok := ctx.Deadline()

	if ok {
		t.Error("expected a deadline to be absent")
	}

	ctx, _ = StrictlyWithDeadline(ctx, nearFuture)
	deadline, ok := ctx.Deadline()
	if diff := cmp.Diff(deadline, nearFuture); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
	if !ok {
		t.Errorf("deadline expected")
	}
}

// TestStrictlyWithDeadline_OverrideDeadline tests that we can explicitly add a deadline that is
// later than the current deadline and have the outermost deadline take priority over the inner
// deadline. This is the key difference between WithDeadline and OverrideDeadline.
func TestStrictlyWithDeadline_OverrideDeadline(t *testing.T) {
	// t.Parallel -- Do not run this test in parallel. This test is sensitive to
	//               exactly how long we have waited.
	//               Incidentally, we wait seconds (instead of a small amount of time like a millisecond)
	//               to make our test more robust when run as part of CI.

	var stopTime time.Time
	startTime := time.Now()

	ctx := context.Background()
	ctx, cancel := context.WithDeadline(ctx, startTime.Add(2*time.Second))
	defer cancel()
	ctx, cancel = StrictlyWithDeadline(ctx, startTime.Add(7*time.Second))
	defer cancel()

	select {
	case <-ctx.Done():
		stopTime = time.Now()
	}

	if stopTime.After(startTime.Add(1 * time.Second)) {
		// Do nothing.
	} else {
		t.Errorf("did not wait long enough for inner timeout: start=%v, stop=%v", startTime, stopTime)
	}

	if stopTime.After(startTime.Add(4 * time.Second)) {
		// Do nothing.
	} else {
		t.Errorf("did not wait long enough for outer timeout: start=%v, stop=%v", startTime, stopTime)
	}
}
