// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package retry

import (
	"testing"
	"time"

	"go.chromium.org/luci/common/errors"
)

func TestLimitCount(t *testing.T) {
	t.Run("Fail as reached limit", func(t *testing.T) {
		t.Parallel()
		if err := LimitCount(2, 1*time.Nanosecond, createFunc(2)); err == nil {
			t.Errorf("Expected to fail")
		}
	})
	t.Run("Passed as not reached limit", func(t *testing.T) {
		t.Parallel()
		if err := LimitCount(2, 1*time.Nanosecond, createFunc(1)); err != nil {
			t.Errorf("Expected to pass: %s", err)
		}
	})
	t.Run("Passed with first attemp", func(t *testing.T) {
		t.Parallel()
		if err := LimitCount(0, 1*time.Nanosecond, createFunc(0)); err != nil {
			t.Errorf("Expected to pass: %s", err)
		}
	})
}

func TestLimitTime(t *testing.T) {
	t.Run("Fail as reached limit", func(t *testing.T) {
		t.Parallel()
		if err := LimitTime(1*time.Millisecond, 50*time.Millisecond, createFunc(50)); err == nil {
			t.Errorf("Expected to fail")
		}
	})
	t.Run("Passed as not reached limit", func(t *testing.T) {
		t.Parallel()
		if err := LimitTime(1*time.Millisecond, 50*time.Millisecond, createFunc(10)); err != nil {
			t.Errorf("Expected to pass: %s", err)
		}
	})
	t.Run("Passed with first attemp", func(t *testing.T) {
		t.Parallel()
		if err := LimitTime(1*time.Millisecond, 50*time.Millisecond, createFunc(0)); err != nil {
			t.Errorf("Expected to pass: %s", err)
		}
	})
}

func createFunc(count int) func() error {
	var i int
	return func() error {
		if i < count {
			i++
			return errors.Reason("err for attempt: %d", i).Err()
		}
		return nil
	}
}
