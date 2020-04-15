// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package harness

import (
	"testing"

	"infra/cmd/skylab_swarming_worker/internal/swmbot"
)

func TestUpdateDutState(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		task  string
		state swmbot.HostState
	}{
		{"task1", swmbot.HostReady},
		{"task2", swmbot.HostNeedsReset},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.task, func(t *testing.T) {
			t.Parallel()
			i := &Info{
				BotInfo: &swmbot.LocalState{},
			}
			f := UpdateDutState(tc.task, tc.state)
			f(i)
			if i.labelUpdater.taskName != tc.task {
				t.Errorf("%s - check was incorrect, got: %s, expected: %s", tc.task, i.labelUpdater.taskName, tc.task)
			}
			if i.BotInfo.HostState != tc.state {
				t.Errorf("%s - check was incorrect, got: %s, expected: %s", tc.task, i.BotInfo.HostState, tc.state)
			}
		})
	}
}
