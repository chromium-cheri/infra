// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/oauth2/google"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/common/utils/collection"
)

// PartnerType extends RunType to implement the behavior for handling partner-specific operations in Android build systems.
type PartnerType struct {
	androidapi.RunType
}

// FetchCredentials retrieves Google Cloud service account credentials using a JSON key file specified by the environment.
func (run *PartnerType) FetchCredentials() (*google.Credentials, error) {
	// Read the service account JSON key file
	jsonData, err := os.ReadFile(site.GetServiceAccountPath())
	if err != nil {
		return nil, fmt.Errorf("failed to read key file: %w", err)
	}
	creds, err := google.CredentialsFromJSON(context.Background(), jsonData, androidapi.CloudPlatformScope, androidapi.AndroidBuildInternalScope)
	if err != nil {
		return nil, err
	}
	return creds, nil
}

// String returns a string representation of the PartnerType, specifically "partner".
func (run *PartnerType) String() string {
	return "partner"
}

// ListBuildsForAL retrieves intersecting Android build IDs for specific targets and branching criteria.
func (s *SatlabRpcServiceServer) ListBuildsForAL(ctx context.Context, in *pb.ListBuildsForALRequest) (*pb.ListBuildsForALResponse, error) {
	rt := &PartnerType{}
	t1 := fmt.Sprintf("%s-trunk_staging-userdebug", in.Board)
	t2 := "test_suites_x86_64-trunk_staging"

	req := androidapi.BuildGetRequest{
		Branch:             fmt.Sprintf("partner-%s-temp-main-throttled-fs", in.Board),
		BuildAttemptStatus: "complete",
		BuildType:          "submitted",
		MaxResults:         "100",
		SortingType:        "creationTimestamp",
		Successful:         "true",
		TargetType:         []string{t1, t2},
	}

	logging.Infof(ctx, "calling `list_builds` for android desktop request: %v", req)

	buildApi := androidapi.AndroidBuildFactory()
	resp, err := buildApi.ListBuilds(rt, req)
	if err != nil {
		return nil, err
	}

	var r1 []string
	var r2 []string

	for _, build := range resp.Builds {
		if build.Target.Target == t1 {
			r1 = append(r1, build.BuildID)
		} else if build.Target.Target == t2 {
			r2 = append(r2, build.BuildID)
		}
	}

	return &pb.ListBuildsForALResponse{Builds: collection.Intersection(r1, r2)}, nil
}
