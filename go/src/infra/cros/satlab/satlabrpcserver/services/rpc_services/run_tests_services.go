// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"errors"
	"fmt"
	"infra/cros/satlab/common/site"
	"infra/cros/satlab/common/utils/misc"
	"strings"
	"time"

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

	tagExcludes := parseAdvancedSettings(in.GetSettings())
	tags := []string{
		fmt.Sprintf("suite:%s", in.GetSuite()),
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
		TagIncludes:   tags,
		TagExcludes:   tagExcludes,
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

	tagExcludes := parseAdvancedSettings(in.GetSettings())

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
		TagExcludes:   tagExcludes,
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

	tagExcludes := parseAdvancedSettings(in.GetSettings())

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
		TagExcludes:   tagExcludes,
	}

	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		logging.Errorf(ctx, "gRPC Service error: run_test_plan: %w", err)
		return nil, err
	}
	return &pb.RunTestPlanResponse{BuildLink: buildLink}, nil
}

// RunStorageQual run a storage qualification suite
func (s *SatlabRpcServiceServer) RunStorageQual(ctx context.Context, in *pb.RunStorageQualRequest) (*pb.RunStorageQualResponse, error) {
	if err := s.validateServices(); err != nil {
		return nil, err
	}

	bugId := strings.TrimSpace(in.GetBugId())

	// if bug id is empty, return an error.
	if bugId == "" {
		return nil, errors.New("bug id is empty")
	}

	// test run ID is generated at time of the test request and used to group all trv2 executions within a request
	testRunId := time.Now().UTC().UnixMilli()

	p := "release"
	if misc.IsCustomBuild(in.GetBuild()) {
		p = "local"
	}

	testArgs := fmt.Sprintf("buildartifactsurl=gs://%s/%s-%s/R%s-%s/ bug_id=%s qual_run_id=%d", site.GetGCSPartnerBucket(), in.GetBoard(), p, in.GetMilestone(), in.GetBuild(), bugId, testRunId)

	tagExcludes := parseAdvancedSettings(in.GetSettings())
	tags := []string{
		fmt.Sprintf("suite:%s", in.GetSuite()),
	}

	r := &run.Run{
		Suite:     in.GetSuite(),
		TestArgs:  testArgs,
		Model:     in.GetModel(),
		Board:     in.GetBoard(),
		Milestone: in.GetMilestone(),
		Build:     in.GetBuild(),
		Pool:      in.GetPool(),
		AddedDims: parseDims(in.GetDims()),
		Tags: map[string]string{
			site.BugIDTag:     bugId,
			site.QualRunIDTag: fmt.Sprintf("%d", testRunId),
		},
		TRV2:          true,
		CFT:           true,
		Local:         true,
		TimeoutMins:   site.MaxIshCTPTimeoutMins,
		UploadToCpcon: true,
		MaxInShard:    1,
		TagIncludes:   tags,
		TagExcludes:   tagExcludes,
	}
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.RunStorageQualResponse{BuildLink: buildLink}, nil
}

const dlmSkuIDDim = "label-dlm_sku_id"
const qualificationIDTag = "qualification_id"

// RunQualification runs a generic PVS qualification on the provided hardware
// and software.
func (s *SatlabRpcServiceServer) RunQualification(ctx context.Context, req *pb.RunQualificationRequest) (*pb.RunQualificationResponse, error) {

	// Validate all clients are authenticated properly.
	if err := s.validateServices(); err != nil {
		return nil, err
	}

	// Validate input request parameters.
	if req.GetQualificationId() == "" {
		return nil, errors.New("qualification id is empty")
	}
	if req.GetBoard() == "" {
		return nil, errors.New("board is empty")
	}
	if req.GetModel() == "" {
		return nil, errors.New("model is empty")
	}
	if req.GetMilestone() == "" {
		return nil, errors.New("cros milestone is empty")
	}
	if req.GetVersion() == "" {
		return nil, errors.New("cros version is empty")
	}
	if req.GetCentralizedSuite() == "" {
		return nil, errors.New("centralized suite is empty")
	}
	if req.GetPool() == "" {
		return nil, errors.New("pool is empty")
	}

	// Construct and trigger CTP request.
	dims := parseDims(req.GetDims())
	if req.GetDlmSkuId() != "" {
		dims[dlmSkuIDDim] = req.GetDlmSkuId()
	}

	p := "release"
	if misc.IsCustomBuild(req.GetVersion()) {
		p = "local"
	}

	buildArtifactsURL := fmt.Sprintf(
		"gs://%s/%s-%s/R%s-%s/",
		site.GetGCSPartnerBucket(),
		req.GetBoard(),
		p,
		req.GetMilestone(),
		req.GetVersion(),
	)

	tagExcludes := parseAdvancedSettings(req.GetSettings())
	tags := []string{
    fmt.Sprintf("suite:centralizedsuite:%v", req.GetCentralizedSuite()),
	}

	r := &run.Run{
		Board:     req.GetBoard(),
		Model:     req.GetModel(),
		Milestone: req.GetMilestone(),
		Build:     req.GetVersion(),
		Suite:     fmt.Sprintf("centralizedsuite:%v", req.GetCentralizedSuite()),
		Pool:      req.GetPool(),
		AddedDims: dims,
		TestArgs:  fmt.Sprintf("buildartifactsurl=%v", buildArtifactsURL),
		Tags: map[string]string{
			qualificationIDTag: req.GetQualificationId(),
		},
		TRV2:             true,
		CFT:              true,
		RunCtpv2WithQs:   true,
		IsIncrementalRun: req.GetIsIncrementalRun(),
		Local:            true,
		TimeoutMins:      site.MaxIshCTPTimeoutMins,
		MaxInShard:       1,
		TagIncludes:      tags,
		TagExcludes:      tagExcludes,
	}
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start ctp build: %w", err)
	}
	return &pb.RunQualificationResponse{BuildLink: buildLink}, nil
}

// parseAdvancedSettings convert the settings to `tagExcludes`
func parseAdvancedSettings(settings *pb.AdvancedSettings) []string {
	if settings.GetExcludeGoogleOnlyTests() {
		return []string{"group:chromeos_internal"}
	}

	return []string{}
}
