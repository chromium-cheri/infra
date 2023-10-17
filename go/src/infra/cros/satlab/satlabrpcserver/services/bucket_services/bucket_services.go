// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package bucket_services

import (
	"context"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
)

// TestPlanData is a structure that we contains the
// `test_platform.Request_TestPlan` and the plan name.
type TestPlanData struct {
	// Name the plan name
	Name string

	// Plan the plan information of suite or test.
	Plan *test_platform.Request_TestPlan
}

// IBucketServices is the interface that provide the services
// It should not contain any `Business Logic` here, because it
// is to mock the interface for testing.
type IBucketServices interface {
	// IsBucketInAsia returns boolean. Check the given bucket is in asia.
	IsBucketInAsia(ctx context.Context) (bool, error)

	// GetMilestones returns all milestones from the bucket by given board.
	GetMilestones(ctx context.Context, board string) ([]string, error)

	// GetBuilds returns all build versions from the bucket by given board and milestone.
	GetBuilds(ctx context.Context, board string, milestone int32) ([]string, error)

	// ListTestplans list all testplan json in partner bucket under a `testplans` folder
	ListTestplans(ctx context.Context) ([]*TestPlanData, error)

	// Close clean up
	Close() error
}
