// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"testing"

	"github.com/kylelemons/godebug/pretty"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"

	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/migration/scheduler"
)

func TestTrafficSplit(t *testing.T) {
	// TODO(pprabhu) Pull out trafficSplitWithRule*s*

	var cases = []struct {
		Tag                 string
		TrafficSplitConfig  *scheduler.TrafficSplit
		Request             *test_platform.Request
		WantAutotestRequest *test_platform.Request
		WantSkylabRequest   *test_platform.Request
	}{
		// TODO(pprabhu): Add separate test for unknown rule returning error.
		{
			Tag:                 "(unmanaged pool, model) match for autotest",
			TrafficSplitConfig:  trafficSplitWithRule(unmanagedPoolRule("link", "link", "toolchain", scheduler.Backend_BACKEND_AUTOTEST)),
			Request:             unmanagedPoolRequest("link", "", "toolchain"),
			WantAutotestRequest: unmanagedPoolRequest("link", "", "toolchain"),
		},
		{
			Tag:                 "(unmanaged pool, buildTarget) match for autotest",
			TrafficSplitConfig:  trafficSplitWithRule(unmanagedPoolRule("link", "link", "toolchain", scheduler.Backend_BACKEND_AUTOTEST)),
			Request:             unmanagedPoolRequest("", "link", "toolchain"),
			WantAutotestRequest: unmanagedPoolRequest("", "link", "toolchain"),
		},
		{
			Tag:                "(unmanaged pool, model) match for skylab",
			TrafficSplitConfig: trafficSplitWithRule(unmanagedPoolRule("link", "link", "toolchain", scheduler.Backend_BACKEND_SKYLAB)),
			Request:            unmanagedPoolRequest("link", "", "toolchain"),
			WantSkylabRequest:  unmanagedPoolRequest("link", "", "toolchain"),
		},
		{
			Tag:                "(unmanaged pool, buildTarget) match for skylab",
			TrafficSplitConfig: trafficSplitWithRule(unmanagedPoolRule("link", "link", "toolchain", scheduler.Backend_BACKEND_SKYLAB)),
			Request:            unmanagedPoolRequest("", "link", "toolchain"),
			WantSkylabRequest:  unmanagedPoolRequest("", "link", "toolchain"),
		},
	}

	for _, c := range cases {
		t.Run(c.Tag, func(t *testing.T) {
			resp, err := determineTrafficSplit(
				&steps.SchedulerTrafficSplitRequest{
					Request: c.Request,
				},
				c.TrafficSplitConfig,
			)
			if err != nil {
				t.Fatalf("error in determineTrafficSplit: %s", err)
			}
			if diff := pretty.Compare(c.WantAutotestRequest, resp.AutotestRequest); diff != "" {
				t.Errorf("Incorrect autotest request, -want, +got: %s", diff)
			}
			if diff := pretty.Compare(c.WantSkylabRequest, resp.SkylabRequest); diff != "" {
				t.Errorf("Incorrect skylab request, -want, +got: %s", diff)
			}
		})
	}
}

func trafficSplitWithRule(rule *scheduler.Rule) *scheduler.TrafficSplit {
	return &scheduler.TrafficSplit{
		Rules: []*scheduler.Rule{rule},
	}
}

func unmanagedPoolRule(model, buildTarget, pool string, backend scheduler.Backend) *scheduler.Rule {
	return &scheduler.Rule{
		Request: &scheduler.Request{
			Scheduling: &test_platform.Request_Params_Scheduling{
				Pool: &test_platform.Request_Params_Scheduling_UnmanagedPool{UnmanagedPool: pool},
			},
			Model:       model,
			BuildTarget: &chromiumos.BuildTarget{Name: buildTarget},
		},
		Backend: backend,
	}
}

// unmanagedPoolRequest creates a test_platform.Request.
//
// The created Request includes model and buildTarget only if non-empty.
func unmanagedPoolRequest(model, buildTarget, pool string) *test_platform.Request {
	r := test_platform.Request{
		Params: &test_platform.Request_Params{
			Scheduling: &test_platform.Request_Params_Scheduling{
				Pool: &test_platform.Request_Params_Scheduling_UnmanagedPool{UnmanagedPool: pool},
			},
		},
	}
	if model != "" {
		r.Params.HardwareAttributes = &test_platform.Request_Params_HardwareAttributes{
			Model: model,
		}
	}
	if buildTarget != "" {
		r.Params.SoftwareAttributes = &test_platform.Request_Params_SoftwareAttributes{
			BuildTarget: &chromiumos.BuildTarget{Name: buildTarget},
		}
	}
	return &r
}
