// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"infra/cros/satlab/common/site"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/common/logging"

	"infra/cros/satlab/common/run"
)

// Run suite triggers the test suite on the satlab. Right now, this is implemented using CTPBuildRequest
func (s *SatlabRpcServiceServer) RunSuite(ctx context.Context, in *pb.RunSuiteRequest) (*pb.RunSuiteResponse, error) {
	logging.Infof(ctx, "gRPC Service triggered: run_suite")

	if err := s.validateServices(); err != nil {
		return nil, err
	}

	r := &run.Run{
		Suite:         in.GetSuite(),
		Model:         in.GetModel(),
		Board:         in.GetBuildTarget(),
		Milestone:     in.GetMilestone(),
		Build:         in.GetBuildVersion(),
		Pool:          in.GetPool(),
		AddedDims:     parseDims(in.GetDims()),
		TimeoutMins:   site.MaxIshCTPTimeoutMins,
		Local:         true,
		CFT:           in.GetSettings().GetCft(),
		TRV2:          in.GetSettings().GetTrv2(),
		UploadToCpcon: in.GetSettings().GetUploadToCpcon(),
		TagsExclusion: in.GetSettings().GetTagsExclustion(),
	}
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		logging.Errorf(ctx, "gRPC Service error: run_suite: %w", err)
		return nil, err
	}
	return &pb.RunSuiteResponse{BuildLink: buildLink}, nil
}

func (s *SatlabRpcServiceServer) RunTest(ctx context.Context, in *pb.RunTestRequest) (*pb.RunTestResponse, error) {
	logging.Infof(ctx, "gRPC Service triggered: run_test")

	if err := s.validateServices(); err != nil {
		return nil, err
	}

	r := &run.Run{
		Tests:         in.GetTests(),
		TestArgs:      in.GetTestArgs(),
		Board:         in.GetBoard(),
		Model:         in.GetModel(),
		Milestone:     in.GetMilestone(),
		Build:         in.GetBuild(),
		Pool:          in.GetPool(),
		AddedDims:     parseDims(in.GetDims()),
		TimeoutMins:   site.MaxIshCTPTimeoutMins,
		Local:         true,
		CFT:           in.GetSettings().GetCft(),
		TRV2:          in.GetSettings().GetTrv2(),
		UploadToCpcon: in.GetSettings().GetUploadToCpcon(),
		TagsExclusion: in.GetSettings().GetTagsExclustion(),
	}
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		logging.Errorf(ctx, "gRPC Service error: run_test: %w", err)
		return nil, err
	}
	return &pb.RunTestResponse{BuildLink: buildLink}, nil
}

func (s *SatlabRpcServiceServer) RunTestPlan(ctx context.Context, in *pb.RunTestPlanRequest) (*pb.RunTestPlanResponse, error) {
	logging.Infof(ctx, "gRPC Service triggered: run_test_plan")

	if err := s.validateServices(); err != nil {
		return nil, err
	}

	r := &run.Run{
		Board:         in.GetBoard(),
		Model:         in.GetModel(),
		Milestone:     in.GetMilestone(),
		Build:         in.GetBuild(),
		Pool:          in.GetPool(),
		Testplan:      in.GetTestPlanName(),
		AddedDims:     parseDims(in.GetDims()),
		TimeoutMins:   site.MaxIshCTPTimeoutMins,
		Local:         true,
		CFT:           in.GetSettings().GetCft(),
		TRV2:          in.GetSettings().GetTrv2(),
		UploadToCpcon: in.GetSettings().GetUploadToCpcon(),
		TagsExclusion: in.GetSettings().GetTagsExclustion(),
	}

	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		logging.Errorf(ctx, "gRPC Service error: run_test_plan: %w", err)
		return nil, err
	}
	return &pb.RunTestPlanResponse{BuildLink: buildLink}, nil
}
