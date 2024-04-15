// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildbucket

import (
	"encoding/json"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	ctppb "go.chromium.org/chromiumos/infra/proto/go/test_platform/cros_test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/kron"

	"infra/cros/cmd/kron/builds"
)

// setupEventWrapper3dRequest is helper fucntion returns an instance of process3d.EventWrapper3d for testing
func setupEventWrapper3dRequest() *builds.EventWrapper3d {
	return &builds.EventWrapper3d{
		CtpRequests: []*test_platform.Request{
			{
				Params: &test_platform.Request_Params{
					SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
						{
							Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
								ChromeosBuild: "ambassador-release/R124-15823.24.0",
							},
						},
					},
					DddSuite: true,
				},
				TestPlan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "au-perbuild",
						},
					},
				},
			},
			{
				Params: &test_platform.Request_Params{
					SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
						{
							Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
								ChromeosBuild: "atlas-kernelnext-release/R124-15823.24.0",
							},
						},
					},
					DddSuite: true,
				},
				TestPlan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "au-perbuild",
						},
					},
				},
			},
			{
				Params: &test_platform.Request_Params{
					SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
						{
							Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
								ChromeosBuild: "betty-pi-arc-release/R124-15823.24.0",
							},
						},
					},
					DddSuite: true,
				},
				TestPlan: &test_platform.Request_TestPlan{
					Suite: []*test_platform.Request_Suite{
						{
							Name: "au-perbuild",
						},
					},
				},
			},
		},
		Event: &kron.Event{
			ConfigName: "sample3d",
			SuiteName:  "au-perbuild",
			BuildUuid:  "879845652314",
			EventUuid:  "2cb067ad-1068-4f53-8bc6-c9f0ba3cda0e",
		},
	}
}

// TestMergeRequests verifies that the mergeRequests() is properly formatting
// the keys and not mutating the objects.
func TestMergeRequests(t *testing.T) {
	mockEvent1 := &builds.EventWrapper{
		Event: &kron.Event{
			RunUuid:    "",
			EventUuid:  "",
			ConfigName: "test1",
			SuiteName:  "testSuite1",
		},
		CtpRequest: &test_platform.Request{
			Params: &test_platform.Request_Params{
				HardwareAttributes: &test_platform.Request_Params_HardwareAttributes{},
				SoftwareAttributes: &test_platform.Request_Params_SoftwareAttributes{
					BuildTarget: &chromiumos.BuildTarget{
						Name: "testBoard1",
					},
				},
				SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
					{
						Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
							ChromeosBuild: "testboards1-release/R120-156662.080.21",
						},
					},
				},
			},
		},
	}
	mockEvent2 := &builds.EventWrapper{
		Event: &kron.Event{
			RunUuid:    "",
			EventUuid:  "",
			ConfigName: "test2",
			SuiteName:  "testSuite2",
		},
		CtpRequest: &test_platform.Request{
			Params: &test_platform.Request_Params{
				HardwareAttributes: &test_platform.Request_Params_HardwareAttributes{},
				SoftwareAttributes: &test_platform.Request_Params_SoftwareAttributes{
					BuildTarget: &chromiumos.BuildTarget{
						Name: "testBoard2",
					},
				},
				SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
					{
						Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
							ChromeosBuild: "testboards2-release/R120-156662.080.21",
						},
					},
				},
			},
		},
	}
	mockEvent3 := &builds.EventWrapper{
		Event: &kron.Event{
			EventUuid:  "uuid1",
			ConfigName: "test1",
			SuiteName:  "testSuite1",
		},
		CtpRequest: &test_platform.Request{
			Params: &test_platform.Request_Params{
				HardwareAttributes: &test_platform.Request_Params_HardwareAttributes{},
				SoftwareAttributes: &test_platform.Request_Params_SoftwareAttributes{
					BuildTarget: &chromiumos.BuildTarget{
						Name: "testBoard3",
					},
				},
				SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
					{
						Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
							ChromeosBuild: "testboards3-release/R120-156662.080.21",
						},
					},
				},
			},
		},
	}
	mockEvent4 := &builds.EventWrapper{
		Event: &kron.Event{
			EventUuid:  "uuid1",
			ConfigName: "test1",
			SuiteName:  "testSuite1",
		},
		CtpRequest: &test_platform.Request{
			Params: &test_platform.Request_Params{
				HardwareAttributes: &test_platform.Request_Params_HardwareAttributes{},
				SoftwareAttributes: &test_platform.Request_Params_SoftwareAttributes{
					BuildTarget: &chromiumos.BuildTarget{
						Name: "testBoard3",
					},
				},
				SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
					{
						Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
							ChromeosBuild: "testboards3-variant-release/R120-156662.080.21",
						},
					},
				},
			},
		},
	}

	mockEvents := []*builds.EventWrapper{
		mockEvent1,
		mockEvent2,
		mockEvent3,
		mockEvent4,
	}

	expectedProps := &ctppb.CrosTestPlatformProperties{
		Requests: map[string]*test_platform.Request{
			"testboards1.test1.testSuite1": mockEvent1.CtpRequest,
			"testboards3.test1.testSuite1": mockEvent3.CtpRequest,
			"testboards2.test2.testSuite2": mockEvent2.CtpRequest,
			// Test that UUID is added to dedupe a key already used
			"testboards3-variant.test1.testSuite1": mockEvent4.CtpRequest,
		},
	}

	receivedProps := mergeRequests(mockEvents)

	for key, request := range receivedProps.Requests {

		expectedRequest, ok := expectedProps.Requests[key]
		if !ok {
			t.Errorf("key %s was provided in the request map but not expected", key)
			return
		}

		if request != expectedRequest {
			t.Errorf("given request for key %s does not match expected request.", key)
			return
		}
	}
}

// TestCreateCTPInputProperties verifies that createCTPInputProperties() is correctly
// generating ctpRequestInputProps from a given EventWrapper3d object.
func TestCreateCTPInputProperties(t *testing.T) {
	eventWrapper3d := setupEventWrapper3dRequest()

	ctpRequestInputProps := createCTPInputProperties(eventWrapper3d)

	if len(ctpRequestInputProps.GetRequests()) != len(eventWrapper3d.CtpRequests) {
		t.Errorf("ctpRequestInputProps.Requests length expected to be equal %d", len(eventWrapper3d.CtpRequests))
	}

	expectedRequestKeys := []string{
		"ambassador.sample3d.au-perbuild",
		"atlas-kernelnext.sample3d.au-perbuild",
		"betty-pi-arc.sample3d.au-perbuild",
	}

	for _, expectedRequestKey := range expectedRequestKeys {
		if _, ok := ctpRequestInputProps.Requests[expectedRequestKey]; !ok {
			t.Errorf("ctpRequestInputProps.Requests expected to have %s", expectedRequestKey)
		}
	}

}

// TestEventWrapper3dToBBRequest verifies that eventWrapper3dToBBRequest() is correctly
// generating BB request for a given EventWrapper3d object.
func TestEventWrapper3dToBBRequest(t *testing.T) {
	eventWrapper3dReq := setupEventWrapper3dRequest()
	actualBBRequest, _ := eventWrapper3dToBBRequest(eventWrapper3dReq, false, true)
	expectedBBRequest := `{"builder":{"project":"chromeos","bucket":"testplatform","builder":"cros_test_platform-dev"},"properties":{"requests":{"ambassador.sample3d.au-perbuild":{"params":{"dddSuite":true,"softwareDependencies":[{"chromeosBuild":"ambassador-release/R124-15823.24.0"}]},"testPlan":{"suite":[{"name":"au-perbuild"}]}},"atlas-kernelnext.sample3d.au-perbuild":{"params":{"dddSuite":true,"softwareDependencies":[{"chromeosBuild":"atlas-kernelnext-release/R124-15823.24.0"}]},"testPlan":{"suite":[{"name":"au-perbuild"}]}},"betty-pi-arc.sample3d.au-perbuild":{"params":{"dddSuite":true,"softwareDependencies":[{"chromeosBuild":"betty-pi-arc-release/R124-15823.24.0"}]},"testPlan":{"suite":[{"name":"au-perbuild"}]}}}},"tags":[{"key":"kron-run"},{"key":"suite","value":"au-perbuild"},{"key":"label-suite","value":"au-perbuild"},{"key":"user_agent","value":"kron"},{"key":"suite-scheduler-config","value":"sample3d"},{"key":"label-image","value":"ambassador-release/R124-15823.24.0"},{"key":"label-image","value":"atlas-kernelnext-release/R124-15823.24.0"},{"key":"label-image","value":"betty-pi-arc-release/R124-15823.24.0"},{"key":"build-id","value":"879845652314"},{"key":"event-id","value":"2cb067ad-1068-4f53-8bc6-c9f0ba3cda0e"}],"dry_run":true}`
	json, err := json.Marshal(actualBBRequest)
	if err != nil {
		t.Errorf("json.Marshal failed: %v", err)
	}

	if expectedBBRequest != string(json) {
		t.Errorf("expectedBBRequest %s different from actualBBRequest %s", expectedBBRequest, string(json))
	}
}
