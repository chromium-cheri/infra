// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package schedulers

import (
	"context"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/interfaces"
)

// AbstractScheduler defines abstract scheduler that other schedulers can
// extend.
type AbstractScheduler struct {
	schedulerType interfaces.SchedulerType
}

func NewAbstractScheduler(scType interfaces.SchedulerType) *AbstractScheduler {
	return &AbstractScheduler{schedulerType: scType}
}

func (sc *AbstractScheduler) GetSchedulerType() interfaces.SchedulerType {
	return sc.schedulerType
}

func (sc *AbstractScheduler) Setup(string) error { return nil }

func (sc *AbstractScheduler) ScheduleRequest(context.Context, *buildbucketpb.ScheduleBuildRequest, *build.Step) (*buildbucketpb.Build, string, error) {
	return nil, "", nil
}
