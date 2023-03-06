// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"context"
	"testing"

	"infra/cmd/crosfleet/internal/buildbucket"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"google.golang.org/grpc"

	models "infra/unifiedfleet/api/v1/models"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
)

type fakeUFSClient struct{}

// CheckFleetTestsPolicy checks the fleet test policy for the given test parameters.
func (c fakeUFSClient) CheckFleetTestsPolicy(ctx context.Context, req *ufsapi.CheckFleetTestsPolicyRequest, opt ...grpc.CallOption) (*ufsapi.CheckFleetTestsPolicyResponse, error) {
	return &ufsapi.CheckFleetTestsPolicyResponse{
		IsTestValid: true,
		TestStatus: &ufsapi.TestStatus{
			Code: ufsapi.TestStatus_OK,
		},
	}, nil
}

// GetMachineLSE gets information about a DUT.
func (c fakeUFSClient) GetMachineLSE(ctx context.Context, req *ufsapi.GetMachineLSERequest, opt ...grpc.CallOption) (*models.MachineLSE, error) {
	return nil, nil
}

// GetMachine retrieves the details of the machine.
func (c *fakeUFSClient) GetMachine(ctx context.Context, req *ufsapi.GetMachineRequest, opt ...grpc.CallOption) (*models.Machine, error) {
	return nil, nil
}

func TestSuiteNoModels(t *testing.T) {
	r := suiteRun{
		testCommonFlags: testCommonFlags{
			exitEarly:          true,
			repeats:            1,
			priority:           DefaultSwarmingPriority,
			releaseRetryUrgent: true,
			release:            "R112-15357.0.0",
			board:              "drallion",
			pool:               "DUT_POOL_QUOTA",
		},
		allowDupes: true,
	}
	ctx := context.Background()

	ufs := &fakeUFSClient{}
	bb := &buildbucket.FakeClient{
		Client: buildbucket.FakeBuildClient{
			ExpectedSchedule: []buildbucket.ScheduleParams{
				{
					BuilderName: "cros_test_platform",
					Props: map[string]interface{}{
						"requests.default.params.scheduling.qsAccount": "release_p0",
					},
					Tags: map[string]string{
						"crosfleet-tool": "suite",
						"label-board":    "drallion",
						"label-image":    "drallion-release/R112-15357.0.0",
						"label-pool":     "DUT_POOL_QUOTA",
						"user_agent":     "crosfleet",
					},
				},
			},
		},
	}
	if err := r.innerRun(nil, []string{"bvt-installer"}, ctx, bb, ufs); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSuiteModels(t *testing.T) {
	r := suiteRun{
		testCommonFlags: testCommonFlags{
			exitEarly: true,
			repeats:   1,
			priority:  DefaultSwarmingPriority,
			qsAccount: "release_direct_sched",
			release:   "R112-15357.0.0",
			board:     "drallion",
			models:    []string{"drallion", "drallion360"},
			pool:      "DUT_POOL_QUOTA",
		},
		allowDupes: true,
	}
	ctx := context.Background()

	ufs := &fakeUFSClient{}
	bb := &buildbucket.FakeClient{
		Client: buildbucket.FakeBuildClient{
			ExpectedSchedule: []buildbucket.ScheduleParams{
				{
					BuilderName: "cros_test_platform",
					Props: map[string]interface{}{
						"requests.default.params.scheduling.qsAccount": "release_direct_sched",
					},
					Tags: map[string]string{
						"crosfleet-tool": "suite",
						"label-board":    "drallion",
						"label-model":    "drallion",
						"label-image":    "drallion-release/R112-15357.0.0",
						"label-pool":     "DUT_POOL_QUOTA",
						"user_agent":     "crosfleet",
					},
				}, {
					BuilderName: "cros_test_platform",
					Props: map[string]interface{}{
						"requests.default.params.scheduling.qsAccount": "release_direct_sched",
					},
					Tags: map[string]string{
						"crosfleet-tool": "suite",
						"label-board":    "drallion",
						"label-model":    "drallion360",
						"label-image":    "drallion-release/R112-15357.0.0",
						"label-pool":     "DUT_POOL_QUOTA",
						"user_agent":     "crosfleet",
					},
				},
			},
		},
	}
	err := r.innerRun(nil, []string{"bvt-installer"}, ctx, bb, ufs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSuiteDedupeNoModels_Run(t *testing.T) {
	r := suiteRun{
		testCommonFlags: testCommonFlags{
			exitEarly: true,
			repeats:   1,
			priority:  DefaultSwarmingPriority,
			release:   "R112-15357.0.0",
			board:     "drallion",
			pool:      "DUT_POOL_QUOTA",
		},
	}
	ctx := context.Background()
	suite := "bvt-installer"

	ufs := &fakeUFSClient{}
	bb := &buildbucket.FakeClient{
		ExpectedGetIncompleteBuildsWithTags: []*buildbucket.ExpectedGetWithTagsCall{
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
				},
				Response: []*buildbucketpb.Build{},
			},
		},
		Client: buildbucket.FakeBuildClient{
			ExpectedSchedule: []buildbucket.ScheduleParams{
				{
					BuilderName: "cros_test_platform",
					Props: map[string]interface{}{
						"requests.default.params.scheduling.priority": "140",
					},
					Tags: map[string]string{
						"crosfleet-tool": "suite",
						"label-board":    "drallion",
						"label-image":    "drallion-release/R112-15357.0.0",
						"label-pool":     "DUT_POOL_QUOTA",
						"user_agent":     "crosfleet",
					},
				},
			},
		},
	}
	err := r.innerRun(nil, []string{suite}, ctx, bb, ufs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSuiteDedupeNoModels_NoRun(t *testing.T) {
	r := suiteRun{
		testCommonFlags: testCommonFlags{
			exitEarly: true,
			repeats:   1,
			priority:  DefaultSwarmingPriority,
			release:   "R112-15357.0.0",
			board:     "drallion",
			pool:      "DUT_POOL_QUOTA",
		},
	}
	ctx := context.Background()
	suite := "bvt-installer"

	ufs := &fakeUFSClient{}
	bb := &buildbucket.FakeClient{
		ExpectedGetIncompleteBuildsWithTags: []*buildbucket.ExpectedGetWithTagsCall{
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
				},
				Response: []*buildbucketpb.Build{
					{
						Builder: &buildbucketpb.BuilderID{
							Builder: "cros_test_platform",
						},
						Status: buildbucketpb.Status_SCHEDULED,
						Tags: []*buildbucketpb.StringPair{
							{
								Key:   "label-image",
								Value: "drallion-release/R112-15357.0.0",
							},
							{
								Key:   "label-suite",
								Value: suite,
							},
						},
					},
				},
			},
		},
		Client: buildbucket.FakeBuildClient{},
	}
	err := r.innerRun(nil, []string{suite}, ctx, bb, ufs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSuiteDedupeModels_Run(t *testing.T) {
	r := suiteRun{
		testCommonFlags: testCommonFlags{
			exitEarly: true,
			repeats:   1,
			priority:  DefaultSwarmingPriority,
			release:   "R112-15357.0.0",
			board:     "drallion",
			models:    []string{"drallion", "drallion360"},
			pool:      "DUT_POOL_QUOTA",
		},
	}
	ctx := context.Background()
	suite := "bvt-installer"

	ufs := &fakeUFSClient{}
	bb := &buildbucket.FakeClient{
		ExpectedGetIncompleteBuildsWithTags: []*buildbucket.ExpectedGetWithTagsCall{
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
					"label-model":    "drallion",
				},
				Response: []*buildbucketpb.Build{
					{
						Builder: &buildbucketpb.BuilderID{
							Builder: "cros_test_platform",
						},
						Status: buildbucketpb.Status_SCHEDULED,
						Tags: []*buildbucketpb.StringPair{
							{
								Key:   "label-image",
								Value: "drallion-release/R112-15357.0.0",
							},
							{
								Key:   "label-suite",
								Value: suite,
							},
							{
								Key:   "label-model",
								Value: "drallion",
							},
						},
					},
				},
			},
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
					"label-model":    "drallion360",
				},
				Response: []*buildbucketpb.Build{},
			},
		},
		Client: buildbucket.FakeBuildClient{
			ExpectedSchedule: []buildbucket.ScheduleParams{
				{
					BuilderName: "cros_test_platform",
					Tags: map[string]string{
						"crosfleet-tool": "suite",
						"label-board":    "drallion",
						"label-image":    "drallion-release/R112-15357.0.0",
						// drallion had an existing run, only expect drallion360
						"label-model": "drallion360",
						"label-pool":  "DUT_POOL_QUOTA",
						"user_agent":  "crosfleet",
					},
				},
			},
		},
	}
	err := r.innerRun(nil, []string{suite}, ctx, bb, ufs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSuiteDedupeModels_NoRun(t *testing.T) {
	r := suiteRun{
		testCommonFlags: testCommonFlags{
			exitEarly: true,
			repeats:   1,
			priority:  DefaultSwarmingPriority,
			release:   "R112-15357.0.0",
			board:     "drallion",
			models:    []string{"drallion", "drallion360"},
			pool:      "DUT_POOL_QUOTA",
		},
	}
	ctx := context.Background()
	suite := "bvt-installer"

	ufs := &fakeUFSClient{}
	bb := &buildbucket.FakeClient{
		ExpectedGetIncompleteBuildsWithTags: []*buildbucket.ExpectedGetWithTagsCall{
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
					"label-model":    "drallion",
				},
				Response: []*buildbucketpb.Build{
					{
						Builder: &buildbucketpb.BuilderID{
							Builder: "cros_test_platform",
						},
						Status: buildbucketpb.Status_SCHEDULED,
						Tags: []*buildbucketpb.StringPair{
							{
								Key:   "label-image",
								Value: "drallion-release/R112-15357.0.0",
							},
							{
								Key:   "label-suite",
								Value: suite,
							},
							{
								Key:   "label-model",
								Value: "drallion",
							},
						},
					},
				},
			},
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
					"label-model":    "drallion360",
				},
				Response: []*buildbucketpb.Build{
					{
						Builder: &buildbucketpb.BuilderID{
							Builder: "cros_test_platform",
						},
						Status: buildbucketpb.Status_SCHEDULED,
						Tags: []*buildbucketpb.StringPair{
							{
								Key:   "label-image",
								Value: "drallion-release/R112-15357.0.0",
							},
							{
								Key:   "label-suite",
								Value: suite,
							},
							{
								Key:   "label-model",
								Value: "drallion360",
							},
						},
					},
				},
			},
			{
				Tags: map[string]string{
					"crosfleet-tool": "suite",
					"user_agent":     "crosfleet",
					"label-image":    "drallion-release/R112-15357.0.0",
					"label-suite":    suite,
					"label-model":    "drallion360",
				},
				Response: []*buildbucketpb.Build{},
			},
		},
		Client: buildbucket.FakeBuildClient{},
	}
	err := r.innerRun(nil, []string{suite}, ctx, bb, ufs)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
