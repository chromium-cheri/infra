// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package timeout_test

import (
	"context"
	"testing"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cmd/cros_test_platform/internal/execution/timeout"
)

func TestNotTimeoutError(t *testing.T) {
	t.Parallel()
	err := errors.New("foo error")
	if timeout.IsTimeoutError(err) {
		t.Errorf("Expected a non-timeout error")
	}
}

func TestTimeoutError(t *testing.T) {
	t.Parallel()
	err := errors.New("foo error")
	err = timeout.AddTag(err)
	if !timeout.IsTimeoutError(err) {
		t.Errorf("Expected a timeout error")
	}
}

func TestAfterDeadline(t *testing.T) {
	t.Parallel()
	err := errors.New("foo error")
	ctx, cancel := context.WithDeadline(context.Background(),
		makeTime("May 2, 2020"),
	)
	defer cancel()
	err = timeout.AddTagIfPastDeadline(ctx, makeTime("May 3, 2020"), err)
	if !timeout.IsTimeoutError(err) {
		t.Errorf("Expected a timeout error")
	}
}

func TestBeforeDeadline(t *testing.T) {
	t.Parallel()
	err := errors.New("foo error")
	ctx, cancel := context.WithDeadline(context.Background(),
		makeTime("May 2, 2020"),
	)
	defer cancel()
	err = timeout.AddTagIfPastDeadline(ctx, makeTime("May 1, 2020"), err)
	if timeout.IsTimeoutError(err) {
		t.Errorf("Expected a non-timeout error")
	}
}

func makeTime(s string) time.Time {
	t, _ := time.Parse("Jan 2, 2006", s)
	return t
}
