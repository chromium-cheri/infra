// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildbucket

import (
	"testing"

	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	bb "go.chromium.org/luci/buildbucket/proto"
)

// TestExtractBuildTarget verifies that extractBuildTarget() correctly extractes buildtarget
// from softwareDependencies.
func TestExtractBuildTarget(t *testing.T) {
	// Test case: chromeos build is found and build target is successfully extracted
	softwareDependencies := []*requestpb.Request_Params_SoftwareDependency{
		{
			Dep: &requestpb.Request_Params_SoftwareDependency_ChromeosBuild{
				ChromeosBuild: "betty-pi-arc-release/R124-15823.24.0",
			},
		},
		{
			Dep: &requestpb.Request_Params_SoftwareDependency_AndroidImageVersion{
				AndroidImageVersion: "android-release/R124-15823.24.0",
			},
		},
	}
	expectedBuildTarget := "betty-pi-arc"

	actualBuildTarget := extractBuildTarget(softwareDependencies)

	if expectedBuildTarget != actualBuildTarget {
		t.Errorf("expectedBuildTarget %s different from actualBuildTarget %s", expectedBuildTarget, actualBuildTarget)
	}
}

// TestAppendTagToSchedulerRequest verifies that appendTagToSchedulerRequest() correctly adds
// tags to ScheduleBuildRequest.
func TestAppendTagToSchedulerRequest(t *testing.T) {

	request := &bb.ScheduleBuildRequest{}

	key := "testKey"
	value := "testValue"
	appendTagToSchedulerRequest(request, key, value)

	if len(request.Tags) != 1 {
		t.Errorf("Expected 1 tag, got %d", len(request.Tags))
	}

	tag := request.Tags[0]
	if tag.Key != key || tag.Value != value {
		t.Errorf("Expected tag with key %s and value %s, got key %s and value %s", key, value, tag.Key, tag.Value)
	}
}

func TestGetBuildImage(t *testing.T) {

	request := &requestpb.Request{
		Params: &requestpb.Request_Params{
			SoftwareDependencies: []*requestpb.Request_Params_SoftwareDependency{
				{
					Dep: &requestpb.Request_Params_SoftwareDependency_AndroidImageVersion{
						AndroidImageVersion: "android-15674.46.0",
					},
				},
				{
					Dep: &requestpb.Request_Params_SoftwareDependency_ChromeosBuild{
						ChromeosBuild: "brya-15674.46.0",
					},
				},
			},
		},
	}
	expectedImage := "brya-15674.46.0"
	actualImage, err := getBuildImage(request)
	if err != nil {
		t.Errorf("Error expected to be nil")
	}

	if actualImage != expectedImage {
		t.Errorf("expectedImage %s different from actualImage %s", expectedImage, actualImage)
	}
}

func TestGetBuildImage_NoChromeosBuild(t *testing.T) {

	request := &requestpb.Request{
		Params: &requestpb.Request_Params{
			SoftwareDependencies: []*requestpb.Request_Params_SoftwareDependency{
				{
					Dep: &requestpb.Request_Params_SoftwareDependency_AndroidImageVersion{
						AndroidImageVersion: "android-15674.46.0",
					},
				},
			},
		},
	}
	expectedImage := ""
	actualImage, err := getBuildImage(request)
	if err == nil {
		t.Errorf("Error expected to be not nil")
	}

	if actualImage != expectedImage {
		t.Errorf("expectedImage %s different from actualImage %s", expectedImage, "")
	}
}
