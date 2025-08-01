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

const MaxBuilds = 10

// ListAndroidBuilds retrieves intersecting Android build IDs for specific targets and branching criteria.
func (s *SatlabRpcServiceServer) ListAndroidBuilds(ctx context.Context, in *pb.ListAndroidBuildsRequest) (*pb.ListAndroidBuildsResponse, error) {
	rt := &android_services.PartnerType{}
	t1 := fmt.Sprintf("%s-trunk_staging-userdebug", in.Board)

	var targets []string
	targets = append(targets, t1)
	if t1 != in.Target {
		targets = append(targets, in.Target)
	}

	req := androidapi.BuildGetRequest{
		Branch:             fmt.Sprintf("partner-%s-temp-main-throttled-fs", in.Board),
		BuildAttemptStatus: "complete",
		BuildType:          "submitted",
		MaxResults:         "100",
		SortingType:        "creationTimestamp",
		Successful:         "true",
		TargetType:         targets,
	}

	logging.Infof(ctx, "calling `list_builds` for android desktop request: %v", req)

	buildApi := androidapi.AndroidBuildFactory()
	resp, err := buildApi.ListBuilds(rt, req)
	if err != nil {
		return nil, err
	}
	var res []string

	if len(targets) == 1 {
		for _, build := range resp.Builds {
			res = append(res, build.BuildID)
			if len(res) == 10 {
				break
			}
		}
	} else if len(targets) == 2 {
		var r1 []string
		var r2 []string

		for _, build := range resp.Builds {
			if build.Target.Target == t1 {
				r1 = append(r1, build.BuildID)
			} else if build.Target.Target == in.Target {
				r2 = append(r2, build.BuildID)
			}
		}

		res = collection.Intersection(r1, r2)
	} else {
		logging.Errorf(ctx, "unknown targets: %v\n", targets)
	}

	if len(res) > MaxBuilds {
		res = res[:MaxBuilds]
	}

	return &pb.ListAndroidBuildsResponse{Builds: res}, nil
}

// ListAndroidSuites retrieves a filtered list of Android test suite artifacts based on the provided request criteria.
func (s *SatlabRpcServiceServer) ListAndroidSuites(ctx context.Context, in *pb.ListAndroidSuitesRequest) (*pb.ListAndroidSuitesResponse, error) {
	req := android_services.SuiteGetRequest{
		BuildID:    in.BuildId,
		Target:     in.Target,
		NameRegexp: "-tests_list.zip$",
	}

	resp, err := android_services.ListSuites(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidSuitesResponse{Suites: resp}, nil
}

// ListAndroidBranches retrieves a list of Android branches based on the specified board.
func (s *SatlabRpcServiceServer) ListAndroidBranches(ctx context.Context, in *pb.ListAndroidBranchesRequest) (*pb.ListAndroidBranchesResponse, error) {
	req := android_services.BranchGetRequest{Board: in.Board}

	resp, err := android_services.ListBranches(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidBranchesResponse{Branches: resp}, nil
}

// ListAndroidTargets retrieves a list of Android build targets for a specified branch using the provided request data.
func (s *SatlabRpcServiceServer) ListAndroidTargets(ctx context.Context, in *pb.ListAndroidTargetsRequest) (*pb.ListAndroidTargetsResponse, error) {
	req := android_services.TargetGetRequest{Branch: in.Branch}

	resp, err := android_services.ListTargets(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidTargetsResponse{Targets: resp}, nil
}

// ListAndroidTestModules retrieves a list of Android test modules based on the requested build ID, target, and suite criteria.
func (s *SatlabRpcServiceServer) ListAndroidTestModules(ctx context.Context, in *pb.ListAndroidTestModulesRequest) (*pb.ListAndroidTestModulesResponse, error) {
	req := android_services.TestModulesGetRequest{BuildID: in.BuildId, Target: in.Target, Suite: in.Suite}

	resp, err := android_services.ListTestModules(ctx, req)
	if err != nil {
		return nil, err
	}

	return &pb.ListAndroidTestModulesResponse{Modules: resp}, nil
}
