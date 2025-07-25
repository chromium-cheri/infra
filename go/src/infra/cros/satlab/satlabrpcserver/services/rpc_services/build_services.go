// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpc_services

import (
	"context"
	"fmt"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/common/logging"

	androidapi "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	"go.chromium.org/infra/cros/satlab/common/services/android_services"
	"go.chromium.org/infra/cros/satlab/common/utils/collection"
)

// ListALBuilds retrieves intersecting Android build IDs for specific targets and branching criteria.
func (s *SatlabRpcServiceServer) ListALBuilds(ctx context.Context, in *pb.ListALBuildsRequest) (*pb.ListALBuildsResponse, error) {
	rt := &android_services.PartnerType{}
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

	return &pb.ListALBuildsResponse{Builds: collection.Intersection(r1, r2)}, nil
}

func (s *SatlabRpcServiceServer) ListALSuites(ctx context.Context, in *pb.ListALSuitesRequest) (*pb.ListALSuitesResponse, error) {
	req := android_services.SuiteGetRequest{
		BuildID:    in.BuildId,
		Target:     "test_suites_x86_64-trunk_staging",
		NameRegexp: "-tests_list.zip$",
	}

	resp, err := android_services.ListSuites(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListALSuitesResponse{
		Suites: resp,
	}, nil
}
