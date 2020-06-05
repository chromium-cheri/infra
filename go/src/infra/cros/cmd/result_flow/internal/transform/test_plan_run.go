// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package transform transforms build data to test_platform.analytics.TestPlanRun.
package transform

import (
	"fmt"

	structpb "github.com/golang/protobuf/ptypes/struct"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/analytics"
	pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
)

// ToTestPlanRuns derives TestPlanRun entities from a CTP build.
func ToTestPlanRuns(b *pb.Build) ([]*analytics.TestPlanRun, error) {

	if b.Input == nil {
		return nil, fmt.Errorf("Build has no request found, %d", b.GetId())
	}

	ctpReqs, err := getCTPRequests(b.GetInput().GetProperties().GetFields())
	if err != nil {
		return nil, errors.Annotate(err, "Failed to extract request from build %d", b.GetId()).Err()
	}
	return genTestPlanRuns(b, ctpReqs)
}

func genTestPlanRuns(b *pb.Build, mreq map[string]*test_platform.Request) ([]*analytics.TestPlanRun, error) {
	url := inferExecutionURL(b.GetId())
	status := transformBuildStatus(b)
	timeline := getBuildTimeline(b)
	var res []*analytics.TestPlanRun
	for key, req := range mreq {
		res = append(
			res,
			&analytics.TestPlanRun{
				Uid:           createUID(key, b.GetId()),
				Suite:         getSuiteName(req),
				ExecutionUrl:  url,
				DutPool:       getDutPool(req),
				BuildTarget:   getBuildTarget(req),
				ChromeosBuild: getChromeosBuild(req),
				Status:        status,
				Timeline:      timeline,
			},
		)
	}
	return res, nil
}

func createUID(key string, bID int64) string {
	return fmt.Sprintf("testPlanRuns/%d/%s", bID, key)
}

func getSuiteName(req *test_platform.Request) string {
	suites := req.GetTestPlan().Suite
	return suites[0].GetName()
}

func inferExecutionURL(bID int64) string {
	CTPBuildURLBase := "https://ci.chromium.org/p/chromeos/builders/testplatform/cros_test_platform/b%d"
	return fmt.Sprintf(CTPBuildURLBase, bID)
}

func getDutPool(req *test_platform.Request) string {
	scheduling := req.GetParams().GetScheduling()
	if pool := scheduling.GetUnmanagedPool(); pool != "" {
		return pool
	}
	return scheduling.GetManagedPool().String()
}

func getBuildTarget(req *test_platform.Request) string {
	return req.GetParams().GetSoftwareAttributes().GetBuildTarget().GetName()
}

func getChromeosBuild(req *test_platform.Request) string {
	for _, dep := range req.GetParams().GetSoftwareDependencies() {
		if b := dep.GetChromeosBuild(); b != "" {
			return b
		}
	}
	return ""
}

func getCTPRequests(op map[string]*structpb.Value) (map[string]*test_platform.Request, error) {
	if op == nil {
		return nil, fmt.Errorf("Input is empty")
	}
	if rValue, ok := op["request"]; ok {
		request, err := structPBToRequest(rValue)
		if err != nil {
			return nil, errors.Annotate(err, "extractBuildData").Err()
		}
		return map[string]*test_platform.Request{
			"default": request,
		}, nil
	}
	if raw, ok := op["requests"]; ok {
		r, err := structPBToRequests(raw)
		if err != nil {
			return nil, errors.Annotate(err, "extractBuildData").Err()
		}
		return r, nil
	}
	return nil, fmt.Errorf("Request field is empty")
}
