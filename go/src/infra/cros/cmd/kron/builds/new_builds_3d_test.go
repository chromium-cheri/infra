// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builds

import (
	"context"
	"testing"

	cloudPubsub "cloud.google.com/go/pubsub"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/kron"
	suschpb "go.chromium.org/chromiumos/infra/proto/go/testplans"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
)

// MockBuildsClient is a mock implementation of the BuildsClient interface
type MockBuildsClient struct {
	mock.Mock
}

// GetBuild is a mock implementation for the GetBuild method
func (m *MockBuildsClient) GetBuild(ctx context.Context, in *buildbucketpb.GetBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.Build{}, nil
}

// SearchBuilds is a mock implementation for the SearchBuilds method
func (m *MockBuildsClient) SearchBuilds(ctx context.Context, in *buildbucketpb.SearchBuildsRequest, opts ...grpc.CallOption) (*buildbucketpb.SearchBuildsResponse, error) {
	// Mock behavior: return a dummy response or an error
	return &buildbucketpb.SearchBuildsResponse{}, nil
}

// UpdateBuild is a mock implementation for the UpdateBuild method
func (m *MockBuildsClient) UpdateBuild(ctx context.Context, in *buildbucketpb.UpdateBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.Build{}, nil
}

// CancelBuild is a mock implementation for the CancelBuild method
func (m *MockBuildsClient) CancelBuild(ctx context.Context, in *buildbucketpb.CancelBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.Build{}, nil
}

// Batch is a mock implementation for the Batch method
func (m *MockBuildsClient) Batch(ctx context.Context, in *buildbucketpb.BatchRequest, opts ...grpc.CallOption) (*buildbucketpb.BatchResponse, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.BatchResponse{}, nil
}

// ScheduleBuild is a mock implementation for the ScheduleBuild method
func (m *MockBuildsClient) ScheduleBuild(ctx context.Context, in *buildbucketpb.ScheduleBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.Build{}, nil
}

// CreateBuild is a mock implementation for the CreateBuild method
func (m *MockBuildsClient) CreateBuild(ctx context.Context, in *buildbucketpb.CreateBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.Build{}, nil
}

// SynthesizeBuild is a mock implementation for the SynthesizeBuild method
func (m *MockBuildsClient) SynthesizeBuild(ctx context.Context, in *buildbucketpb.SynthesizeBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.Build{}, nil
}

// GetBuildStatus is a mock implementation for the GetBuildStatus method
func (m *MockBuildsClient) GetBuildStatus(ctx context.Context, in *buildbucketpb.GetBuildStatusRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	// Mock behavior: return a dummy build or an error
	args := m.Called(ctx, in)
	return args.Get(0).(*buildbucketpb.Build), args.Error(1)
}

// StartBuild is a mock implementation for the StartBuild method
func (m *MockBuildsClient) StartBuild(ctx context.Context, in *buildbucketpb.StartBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.StartBuildResponse, error) {
	// Mock behavior: return a dummy build or an error
	return &buildbucketpb.StartBuildResponse{}, nil
}

// TotManager defines operations related to branch identification
type TotManager interface {
	IdentifyBranch(milestone int) suschpb.Branch
}

// MockTotManager is a mock implementation of TotManager interface
type MockTotManager struct {
	mock.Mock
}

// IdentifyBranch is a mock implementation for the IdentifyBranch method
func (m *MockTotManager) IdentifyBranch(milestone int) suschpb.Branch {
	args := m.Called(milestone)
	return args.Get(0).(suschpb.Branch)
}

func TestIsParentBuildStatusComplete(t *testing.T) {
	// Create a mock client
	mockClient := new(MockBuildsClient)

	// Create test cases
	testCases := []struct {
		name           string
		parentBuildID  int64
		build          *buildbucketpb.Build
		expectedStatus bool
	}{
		{
			name:           "Status completed",
			parentBuildID:  123456,
			build:          &buildbucketpb.Build{Id: 123456, Status: buildbucketpb.Status_ENDED_MASK},
			expectedStatus: true,
		},
		{
			name:           "Nil response",
			parentBuildID:  456123,
			build:          nil,
			expectedStatus: false,
		},
		{
			name:           "Not completed",
			parentBuildID:  654321,
			build:          &buildbucketpb.Build{Id: 654321, Status: buildbucketpb.Status_STARTED},
			expectedStatus: false,
		},
	}

	// Iterate over test cases
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up expectations
			mockClient.On("GetBuildStatus", mock.Anything, &buildbucketpb.GetBuildStatusRequest{Id: tc.parentBuildID}).Return(tc.build, nil)

			// Call the function
			status := isBuildStatusComplete(tc.parentBuildID, mockClient)

			// Verify the result
			if tc.expectedStatus != status {
				t.Errorf("Expected status %t different from actual status %t", tc.expectedStatus, status)
			}

			mockClient.AssertExpectations(t)
		})
	}
}

func TestProcessBuildPackagesMap(t *testing.T) {

	// Create a mock client
	mockClient := new(MockBuildsClient)

	buildPackagesMap := make(map[int64]*BuildPackage3d)
	buildPackagesMap[123456] = &BuildPackage3d{
		Branch: suschpb.Branch_BRANCH_UNSPECIFIED,
		Builds: []*kron.Build{
			{
				BuildTarget: "dedede",
				Milestone:   123456,
			},
			{
				BuildTarget: "asurada",
				Milestone:   123456,
			},
			{
				BuildTarget: "brya",
				Milestone:   123456,
			},
		},
	}
	buildPackagesMap[456123] = &BuildPackage3d{
		Builds: []*kron.Build{

			{
				BuildTarget: "asurada",
				Milestone:   456123,
			},
		},
	}
	buildPackagesMap[654321] = &BuildPackage3d{
		Builds: []*kron.Build{
			{
				BuildTarget: "dedede",
				Milestone:   654321,
			},
		},
	}

	expectedBuildPackagesMap := make(map[int64]*BuildPackage3d)
	expectedBuildPackagesMap[123456] = &BuildPackage3d{

		Branch: suschpb.Branch_BRANCH_UNSPECIFIED,
		Builds: []*kron.Build{
			{
				BuildTarget: "dedede",
				Milestone:   123456,
			},
			{
				BuildTarget: "asurada",
				Milestone:   123456,
			},
			{
				BuildTarget: "brya",
				Milestone:   123456,
			},
		},
	}

	testCases := []struct {
		name                     string
		buildPackagesMap         map[int64]*BuildPackage3d
		expectedBuildPackagesMap map[int64]*BuildPackage3d
	}{
		{
			name:                     "Status completed",
			buildPackagesMap:         buildPackagesMap,
			expectedBuildPackagesMap: expectedBuildPackagesMap,
		},
	}
	// Iterate over test cases
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set up expectations
			mockClient.On("GetBuildStatus", mock.Anything, &buildbucketpb.GetBuildStatusRequest{Id: 123456}).Return(&buildbucketpb.Build{Id: 123456, Status: buildbucketpb.Status_ENDED_MASK}, nil)
			mockClient.On("GetBuildStatus", mock.Anything, &buildbucketpb.GetBuildStatusRequest{Id: 456123}).Return(&buildbucketpb.Build{}, nil)
			mockClient.On("GetBuildStatus", mock.Anything, &buildbucketpb.GetBuildStatusRequest{Id: 654321}).Return(&buildbucketpb.Build{Id: 654321, Status: buildbucketpb.Status_STARTED}, nil)

			// Call the function
			processBuildPackagesMap(buildPackagesMap, mockClient)

			// Verify the result
			if len(tc.expectedBuildPackagesMap) != 1 {
				t.Errorf("Expected number of BuildPackage3d in the expectedBuildPackagesMap %d, found %d", 1, len(tc.expectedBuildPackagesMap))
			}
			if _, ok := tc.expectedBuildPackagesMap[123456]; !ok {
				t.Errorf("Expected parent id in expectedBuildPackagesMap %d", 123456)
			}

			mockClient.AssertExpectations(t)
		})
	}

}

// TestAddToBuildPackagesMap tests the addToBuildPackagesMap method.
func TestAddToBuildPackagesMap(t *testing.T) {
	// Create a new instance of NewBuilds3d
	p := Builds3d{
		buildPackagesMap: make(map[int64]*BuildPackage3d),
	}

	parentBuildID := int64(123)
	kronBuild := &kron.Build{}
	msg := &cloudPubsub.Message{}

	p.addToBuildPackagesMap(parentBuildID, kronBuild, msg)

	buildPackage, ok := p.buildPackagesMap[parentBuildID]
	if !ok {
		t.Errorf("Expected BuildPackage3d for parentBuildID %d not found", parentBuildID)
	}
	if len(buildPackage.Builds) != 1 || buildPackage.Builds[0] != kronBuild {
		t.Errorf("Unexpected value in Builds slice for parentBuildID %d", parentBuildID)
	}
	if len(buildPackage.Messages) != 1 || buildPackage.Messages[0] != msg {
		t.Errorf("Unexpected value in Messages slice for parentBuildID %d", parentBuildID)
	}
}
