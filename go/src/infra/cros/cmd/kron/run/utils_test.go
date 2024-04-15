// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"testing"

	cloudPubsub "cloud.google.com/go/pubsub"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/kron"
	"go.chromium.org/chromiumos/infra/proto/go/testplans"

	"infra/cros/cmd/kron/builds"
	"infra/cros/cmd/kron/common"
)

// TestCombineCTPRequests verifies that combineCTPRequests() is properly
// generating the map and not mutating the objects.
func TestCombineCTPRequests(t *testing.T) {
	expectedEventsTestConfig := []*builds.EventWrapper{
		{
			Event: &kron.Event{
				EventUuid: "1",
			},
		},
		{
			Event: &kron.Event{
				EventUuid: "2",
			},
		},
		{
			Event: &kron.Event{
				EventUuid: "3",
			},
		},
		{
			Event: &kron.Event{
				EventUuid: "4",
			},
		},
	}
	expectedEventsTestConfig2 := []*builds.EventWrapper{
		{
			Event: &kron.Event{
				EventUuid: "5",
			},
		},
		{
			Event: &kron.Event{
				EventUuid: "6",
			},
		},
	}

	mockBuilds := []*builds.BuildPackage{
		{
			Build:   &kron.Build{},
			Message: &cloudPubsub.Message{},
			TriggeredConfigs: []*builds.ConfigDetails{
				{
					Config: &testplans.SchedulerConfig{
						Name: "TestConfig",
					},
					Events: []*builds.EventWrapper{
						expectedEventsTestConfig[0],
						expectedEventsTestConfig[1],
					},
				},
			},
		},
		{
			Build:   &kron.Build{},
			Message: &cloudPubsub.Message{},
			TriggeredConfigs: []*builds.ConfigDetails{
				{
					Config: &testplans.SchedulerConfig{
						Name: "TestConfig",
					},
					Events: []*builds.EventWrapper{
						expectedEventsTestConfig[2],
						expectedEventsTestConfig[3],
					},
				},
			},
		},
		{
			Build:   &kron.Build{},
			Message: &cloudPubsub.Message{},
			TriggeredConfigs: []*builds.ConfigDetails{
				{
					Config: &testplans.SchedulerConfig{
						Name: "TestConfig2",
					},
					Events: []*builds.EventWrapper{
						expectedEventsTestConfig2[0],
						expectedEventsTestConfig2[1],
					},
				},
			},
		},
	}

	expectedMap := map[string][]*builds.EventWrapper{
		"TestConfig": {
			expectedEventsTestConfig[0],
			expectedEventsTestConfig[1],
			expectedEventsTestConfig[2],
			expectedEventsTestConfig[3],
		},
		"TestConfig2": {
			expectedEventsTestConfig2[0],
			expectedEventsTestConfig2[1],
		},
	}

	requestMap := combineCTPRequests(mockBuilds)

	for key, eventList := range requestMap {
		// Ensure the key provided is in the expected return map
		expectedEventList, ok := expectedMap[key]
		if !ok {
			t.Errorf("key %s was provided but not in expectedMap", key)
			return
		}

		// Ensure that all events are in the expected map.
		for _, event := range eventList {
			inExpected := false
			for _, expectedEvent := range expectedEventList {
				inExpected = event == expectedEvent
				if inExpected {
					break
				}
			}

			if !inExpected {
				t.Errorf("event %s was not seen in expectedMap[%s]", event.Event.EventUuid, key)
				return
			}
		}
	}

	for key, expectedEventList := range expectedMap {
		// Ensure the key provided is in the expected return map
		eventList, ok := requestMap[key]
		if !ok {
			t.Errorf("key %s was expected but not provided", key)
			return
		}

		// Ensure that all events are in the expected map.
		for _, event := range expectedEventList {
			inExpected := false
			for _, expectedEvent := range eventList {
				inExpected = event == expectedEvent
				if inExpected {
					break
				}
			}

			if !inExpected {
				t.Errorf("event %s was not seen in in the return", event.Event.EventUuid)
				return
			}
		}
	}

}

func TestLimitStagingRequestsSingleConfigOverMax(t *testing.T) {
	mockRequestMap := map[string][]*builds.EventWrapper{
		"suite1": {
			{},
			{},
			{},
			{},
			{},
			{},
		},
	}

	limitedRequestMap := limitStagingRequests(mockRequestMap)

	requestCount := 0

	for _, requestList := range limitedRequestMap {
		for range requestList {
			requestCount += 1
		}
	}

	if requestCount != common.StagingMaxRequests {
		t.Errorf("%d requests expected, got %d", common.StagingMaxRequests, requestCount)
	}
}
func TestLimitStagingRequestsSingleConfigUnderMax(t *testing.T) {
	mockRequestMap := map[string][]*builds.EventWrapper{
		"suite1": {
			{},
			{},
			{},
			{},
		},
	}

	limitedRequestMap := limitStagingRequests(mockRequestMap)

	requestCount := 0

	for _, requestList := range limitedRequestMap {
		for range requestList {
			requestCount += 1
		}
	}

	if requestCount != 4 {
		t.Errorf("%d requests expected, got %d", 4, requestCount)
	}
}

func TestLimitStagingRequestsMultipleConfigsOverMax(t *testing.T) {
	mockRequestMap := map[string][]*builds.EventWrapper{
		"suite1": {
			{},
			{},
			{},
			{},
		},
		"suite2": {
			{},
			{},
			{},
			{},
		},
	}

	limitedRequestMap := limitStagingRequests(mockRequestMap)

	requestCount := 0

	suite1Seen := false
	suite2Seen := false
	for configName, requestList := range limitedRequestMap {
		if configName == "suite1" {
			suite1Seen = true
		}
		if configName == "suite2" {
			suite2Seen = true
		}

		for range requestList {
			requestCount += 1
		}
	}

	if requestCount != common.StagingMaxRequests {
		t.Errorf("%d requests expected, got %d", common.StagingMaxRequests, requestCount)
	}

	if !(suite1Seen && suite2Seen) {
		t.Errorf("Suite 1 and 2 were expected to be seen. suite1Seen:%t\tsuite2Seen:%t", suite1Seen, suite2Seen)
	}
}

func TestLimitStagingRequestsMultipleConfigsUnderMax(t *testing.T) {
	mockRequestMap := map[string][]*builds.EventWrapper{
		"suite1": {
			{},
			{},
			{},
		},
		"suite2": {
			{},
		},
	}

	limitedRequestMap := limitStagingRequests(mockRequestMap)

	requestCount := 0

	suite1Seen := false
	suite2Seen := false
	for configName, requestList := range limitedRequestMap {
		if configName == "suite1" {
			suite1Seen = true
		}
		if configName == "suite2" {
			suite2Seen = true
		}

		for range requestList {
			requestCount++
		}
	}

	if requestCount != 4 {
		t.Errorf("%d requests expected, got %d", 4, requestCount)
	}

	if !(suite1Seen && suite2Seen) {
		t.Errorf("Suite 1 and 2 were expected to be seen. suite1Seen:%t\tsuite2Seen:%t", suite1Seen, suite2Seen)
	}
}

// TestBuild3dCTPRequests verifies build3dCTPRequests() correctly list of ctp requests
// for a given build3dCTPRequests
func TestBuild3dCTPRequests(t *testing.T) {
	config := &testplans.SchedulerConfig{
		Name:  "Sample3d",
		Suite: "au-perbuild",
		Contacts: []*testplans.SchedulerConfig_Contact{
			{
				Email: "varunsrivastav@google.com",
			},
		},
		LaunchCriteria: &testplans.SchedulerConfig_LaunchCriteria{
			LaunchProfile: testplans.SchedulerConfig_LaunchCriteria_NEW_BUILD_3D,
		},
		Branches: []testplans.Branch{
			testplans.Branch_BETA,
			testplans.Branch_CANARY,
			testplans.Branch_STABLE,
			testplans.Branch_DEV,
		},
		TargetOptions: &testplans.SchedulerConfig_TargetOptions{
			ExcludeBoards: []string{
				"amd64-generic",
				"betty",
				"reven",
			},
			ExcludeVariants: []*testplans.BoardVariant{
				{
					Board:   "asurada",
					Variant: "-connectivitynext",
				},
				{
					Board:   "atlas",
					Variant: "-connectivitynext",
				},
				{
					Board:   "betty",
					Variant: "-arc-r",
				},
				{
					Board:   "betty",
					Variant: "-arc-t",
				},
				{
					Board:   "betty",
					Variant: "-arc-v",
				},
				{
					Board:   "caroline",
					Variant: "-userdebug",
				},
				{
					Board:   "brya",
					Variant: "-connectivitynext",
				},
				{
					Board:   "dedede",
					Variant: "-pvs-lab",
				},
				{
					Board:   "elm",
					Variant: "-connectivitynext",
				},
				{
					Board:   "hana",
					Variant: "-connectivitynext",
				},
				{
					Board:   "hatch",
					Variant: "-arc-r",
				},
				{
					Board:   "hatch",
					Variant: "-arc-r-userdebug",
				},
				{
					Board:   "hatch",
					Variant: "-arc-s",
				},
				{
					Board:   "hatch",
					Variant: "-connectivitynext",
				},
				{
					Board:   "herobrine",
					Variant: "-angle",
				},
				{
					Board:   "kevin",
					Variant: "-userdebug",
				},
				{
					Board:   "rammus",
					Variant: "-arc-r-userdebug",
				},
				{
					Board:   "reven",
					Variant: "-kernelnext",
				},
				{
					Board:   "reven",
					Variant: "-vmtest",
				},
				{
					Board:   "rex",
					Variant: "-uwb",
				},
				{
					Board:   "trogdor",
					Variant: "-connectivitynext",
				},
				{
					Board:   "zork",
					Variant: "-connectivitynext",
				},
				{
					Board:   "zork",
					Variant: "-floss",
				},
			},
			AnyModel: true,
		},
		PoolOptions: &testplans.SchedulerConfig_PoolOptions{
			QsAccount: "legacypool-suites",
			Pool:      "MANAGED_POOL_QUOTA",
		},
		RunOptions: &testplans.SchedulerConfig_RunOptions{
			TimeoutMins:                 2340,
			OnlySuccessfulBuildRequired: true,
			RunViaCft:                   true,
		},
		AnalyticsName: "Sample3d",
	}

	buildPackage3d := &builds.BuildPackage3d{
		Builds: []*kron.Build{
			{
				RunUuid:     "12345",
				BuildTarget: "ambassador-release",
				ImagePath:   "gs://chromeos-image-archive/ambassador-release/R124-15823.24.0/image.zip",
				Board:       "ambassador",
				Milestone:   124,
				Version:     "15823.24.0",
				Variant:     "",
				BuildUuid:   "12345",
			},
			{
				RunUuid:     "54321",
				BuildTarget: "atlas-kernelnext-release",
				ImagePath:   "gs://chromeos-image-archive/atlas-kernelnext-release/R124-15823.24.0/image.zip",
				Board:       "atlas",
				Milestone:   124,
				Version:     "15823.24.0",
				Variant:     "kernelnext",
				BuildUuid:   "54321",
			},
		},
		Branch: testplans.Branch_DEV,
	}

	actualCtpReq := build3dCTPRequests(buildPackage3d, config)

	if len(actualCtpReq) != 2 {
		t.Errorf("Expected length of actualCtpReq is %s", actualCtpReq)
	}
	if actualCtpReq[0].GetParams().GetDddSuite() != true {
		t.Errorf("DDDSuite should be set to true")
	}
	if actualCtpReq[0].Params.GetSoftwareDependencies() == nil {
		t.Errorf("Software Dependencies shouldn't be nil")
	}
	if len(actualCtpReq[0].GetParams().GetDecorations().GetTags()) != 8 {
		t.Errorf("Expected length of atgs is %d", 8)
	}
}
