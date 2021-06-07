// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queries

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestNormalizeBrokenByParams(t *testing.T) {
	// t.Parallel()
	// This test is not parallel because the getCurrentTime function
	// is global.

	// We stop time at the time when the test began.
	fakeCurrentTime := time.Unix(123400, 0)

	data := []struct {
		name string
		in   *BrokenByParams
		out  *BrokenByParams
		ok   bool
	}{
		{
			name: "empty",
			in: &BrokenByParams{
				BotID:     "",
				StartTime: 0,
				EndTime:   0,
			},
			out: &BrokenByParams{
				BotID:     "",
				StartTime: 0,
				EndTime:   0,
			},
			ok: false,
		},
		{
			name: "non-empty BotID",
			in: &BrokenByParams{
				BotID:     "a",
				StartTime: 0,
				EndTime:   0,
			},
			out: &BrokenByParams{
				BotID:     "a",
				StartTime: -3600 + fakeCurrentTime.Unix(),
				EndTime:   1 + fakeCurrentTime.Unix(),
			},
			ok: true,
		},
	}

	// We change the current time and restore it when we're done.
	oldGetCurrentTime := getCurrentTime
	getCurrentTime = func() time.Time {
		return fakeCurrentTime
	}
	defer func() { getCurrentTime = oldGetCurrentTime }()

	for _, tt := range data {
		t.Run(tt.name, func(t *testing.T) {
			// t.Parallel()
			// The surrounding test sets the time, so out of paranoia, we do not run in parallel.
			err := tt.in.Normalize()
			if tt.ok {
				if err != nil {
					t.Error(err)
				}
			} else {
				if err == nil {
					t.Error("error expected")
				}
			}
			if diff := cmp.Diff(tt.out, tt.in); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
