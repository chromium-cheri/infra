// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSwarmingTaskIDFromRunID(t *testing.T) {
	t.Parallel()

	Convey(`Can determine a Swarming Task ID given a Run ID`, t, func() {
		for _, tc := range []struct {
			runID  string
			taskID string
		}{
			{"", ""},
			{"1", "0"},
			{"333b5dde194b5611", "333b5dde194b5610"},
		} {
			Convey(fmt.Sprintf(`Can convert Run ID %q into Task ID %q`, tc.runID, tc.taskID), func() {
				So(swarmingTaskIDFromRunID(tc.runID), ShouldEqual, tc.taskID)
			})
		}
	})
}
