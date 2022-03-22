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
