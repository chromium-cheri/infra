// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package transform transforms build data to test_platform.analytics.TestPlanRun.
package transform

import (
	"context"
	"fmt"

	structpb "github.com/golang/protobuf/ptypes/struct"
	"github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/analytics"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// Build presents a CTP builds containing multiple TestPlanRuns.
type Build interface {
	ToTestPlanRuns(context.Context) []*analytics.TestPlanRun
}

type ctpBuild struct {
	id         int64
	status     pb.Status
	createTime *timestamp.Timestamp
	startTime  *timestamp.Timestamp
	endTime    *timestamp.Timestamp
	reqs       map[string]*test_platform.Request
	resps      map[string]*steps.ExecuteResponse
}

// ToTestPlanRuns derives TestPlanRun entities from a CTP build.
func (c *ctpBuild) ToTestPlanRuns(ctx context.Context) []*analytics.TestPlanRun {
	var res []*analytics.TestPlanRun
	for k := range c.reqs {
		res = append(res, c.genTestPlanRun(k))
	}
	return res
}

// LoadRawBuildBucketResp loads a CTP build from Buildbucket response.
func LoadRawBuildBucketResp(ctx context.Context, b *pb.Build) Build {
	c := &ctpBuild{
		id:         b.GetId(),
		status:     b.GetStatus(),
		createTime: b.GetCreateTime(),
		startTime:  b.GetStartTime(),
		endTime:    b.GetEndTime(),
	}
	var err error
	op := b.GetInput().GetProperties().GetFields()
	if op == nil {
		logging.Errorf(ctx, "Build has no intput properties found, %d", b.GetId())
		return nil
	}
	if rValue, ok := op["request"]; ok {
		request, err := structPBToRequest(rValue)
		if err != nil {
			logging.Errorf(ctx, "Failed to extract CTP request: %v", err)
			return nil
		}
		c.reqs = map[string]*test_platform.Request{
			"default": request,
		}
	}
	if raw, ok := op["requests"]; ok {
		if c.reqs, err = structPBToRequests(raw); err != nil {
			logging.Errorf(ctx, "Failed to extract CTP request: %v", err)
			return nil
		}
	}
	op = b.GetOutput().GetProperties().GetFields()
	if op == nil {
		logging.Infof(ctx, "Build has no output properties yet, %d", b.GetId())
		return c
	}
	c.resps, _ = getCTPBuildResponses(op)
	return c
}

func getCTPBuildResponses(op map[string]*structpb.Value) (map[string]*steps.ExecuteResponse, error) {
	if rs, ok := op["compressed_responses"]; ok {
		if b64 := rs.GetStringValue(); b64 != "" {
			responses, err := compressedPBToExecuteResponses(b64)
			if err != nil {
				return nil, errors.Annotate(err, "extractBuildData").Err()
			}
			return responses.TaggedResponses, nil
		}
	}
	return nil, fmt.Errorf("Failed to find response field")
}

func (c *ctpBuild) genTestPlanRun(key string) *analytics.TestPlanRun {
	return &analytics.TestPlanRun{
		Uid:           c.createUID(key),
		Suite:         c.getSuiteName(key),
		ExecutionUrl:  c.inferExecutionURL(),
		DutPool:       c.getDutPool(key),
		BuildTarget:   c.getBuildTarget(key),
		ChromeosBuild: c.getChromeosBuild(key),
		Status:        c.inferTestPlanStatus(key),
		Timeline:      c.getTimeline(),
	}
}

func (c *ctpBuild) createUID(key string) string {
	return fmt.Sprintf("TestPlanRuns/%d/%s", c.id, key)
}

func (c *ctpBuild) getSuiteName(key string) string {
	suites := c.reqs[key].GetTestPlan().Suite
	return suites[0].GetName()
}

func (c *ctpBuild) inferExecutionURL() string {
	CTPBuildURLBase := "https://ci.chromium.org/p/chromeos/builders/testplatform/cros_test_platform/b%d"
	return fmt.Sprintf(CTPBuildURLBase, c.id)
}

func (c *ctpBuild) getDutPool(key string) string {
	scheduling := c.reqs[key].GetParams().GetScheduling()
	if pool := scheduling.GetUnmanagedPool(); pool != "" {
		return pool
	}
	return scheduling.GetManagedPool().String()
}

func (c *ctpBuild) getBuildTarget(key string) string {
	return c.reqs[key].GetParams().GetSoftwareAttributes().GetBuildTarget().GetName()
}

func (c *ctpBuild) getChromeosBuild(key string) string {
	for _, dep := range c.reqs[key].GetParams().GetSoftwareDependencies() {
		if b := dep.GetChromeosBuild(); b != "" {
			return b
		}
	}
	return ""
}

func (c *ctpBuild) inferTestPlanStatus(key string) *analytics.Status {
	if c.resps == nil {
		return nil
	}
	resp, ok := c.resps[key]
	if resp == nil || !ok {
		return nil
	}
	return &analytics.Status{
		Value: resp.GetState().GetLifeCycle().String(),
	}
}

func (c *ctpBuild) getTimeline() *analytics.Timeline {
	// TODO: consider a way to present abandon time.
	return &analytics.Timeline{
		CreateTime: c.createTime,
		StartTime:  c.startTime,
		EndTime:    c.endTime,
	}
}
