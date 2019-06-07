// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package skylab_backend implements helpers used by the skylab-backend subcommand.
package skylab_backend

import (
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"

	"infra/libs/skylab/swarming_worker"
)


// RunningTest represents all the attempts to run a particular enumerated
// test against a skylab backend.
type RunningTest struct {
	test *steps.EnumerationResponse_Test

	AttemptRequestIDs [] string
	Completed bool
}

func (r *RunningTest) ToRequest(swarming_worker.Environment) *swarming.SwarmingRpcsNewTaskRequest
{
	
}