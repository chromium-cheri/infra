// Copyright 2020 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cli

import (
	"context"
	"infra/chromeperf/pinpoint"
	"testing"
)

type startedJob struct {
	Benchmark     string
	Configuration string
	Story         string
	StoryTags     []string
}

type fakePinpointClient struct {
	Jobs []startedJob
}

func (c *fakePinpointClient) ScheduleJob(ctx context.Context, in *ScheduleJobRequest, opts ...grpc.CallOption) (*pinpoint.Job, error) {
	out := new(pinpoint.Job)
	c.Jobs = append(c.Jobs, startedJob{
		Benchmark:     in.Job.Arguments.Benchmark,
		Configuration: in.Job.Config,
		Story:         in.Job.Arguments.Story,
		StoryTags:     in.Job.Arguments.StoryTags,
	})
	return out, nil
}

func (c *fakePinpointClient) GetJob(ctx context.Context, in *GetJobRequest, opts ...grpc.CallOption) (*pinpoint.Job, error) {
	return nil, nil
}

func (c *fakePinpointClient) ListJobs(ctx context.Context, in *ListJobsRequest, opts ...grpc.CallOption) (*pinpoint.ListJobsResponse, error) {
	return nil, nil
}

func (c *fakePinpointClient) CancelJob(ctx context.Context, in *CancelJobRequest, opts ...grpc.CallOption) (*pinpoint.Job, error) {
	return nil, nil
}

func TestBatchPresetKickoff(t *testing.T) {
	batch := []telemetryBatchExperiment{
		telemetryBatchExperiment {
			Benchmark: "desktop",
			Configs: []string{"linux", "win"},
			Stories: []string{"dsA", "dsB"},
			StoryTags: []string{},
		},
		telemetryBatchExperiment {
			Benchmark: "mobile",
			Configs: []string{"pixel"},
			Stories: []string{"msA"},
			StoryTags: []string{"tagA","tagB"},
		}
	}
	runner := experimentTelemetryRun{}
	experiment := pinpoint.Experiment{}

	// No CLI flag overrides
	c := fakePinpointClient{}
	runner.runBatchJob(nil, c, batch, experiment, "", "", []string{}, []string{})
	expected := []startedJob {
		startedJob {
			Benchmark: "desktop",
			Configuration: "linux",
			Story: "dsA"
			StoryTags: []string[]
		},
		startedJob {
			Benchmark: "desktop",
			Configuration: "linux",
			Story: "dsB"
			StoryTags: []string[]
		},
		startedJob {
			Benchmark: "desktop",
			Configuration: "win",
			Story: "dsA"
			StoryTags: []string[]
		},
		startedJob {
			Benchmark: "desktop",
			Configuration: "win",
			Story: "dsB"
			StoryTags: []string[]
		},
		startedJob {
			Benchmark: "mobile",
			Configuration: "pixel",
			Story: "",
			StoryTags: []string{"tagA","tagB"},
		},
	}
	So(reflect.DeepEqual(c.Jobs, expected), ShouldBeTrue)
}
