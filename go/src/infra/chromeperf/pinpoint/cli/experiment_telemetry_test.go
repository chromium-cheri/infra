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
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	. "github.com/smartystreets/goconvey/convey"
	grpc "google.golang.org/grpc"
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

func less(x, y startedJob) bool {
	if x.Benchmark != y.Benchmark {
		return x.Benchmark < y.Benchmark
	} else if x.Configuration != y.Configuration {
		return x.Configuration < y.Configuration
	} else if x.Story != y.Story {
		return x.Story < y.Story
	} else if len(x.StoryTags) != len(y.StoryTags) {
		return len(x.StoryTags) < len(y.StoryTags)
	} else {
		for i := range x.StoryTags {
			if x.StoryTags[i] != y.StoryTags[i] {
				return x.StoryTags[i] < y.StoryTags[i]
			}
		}
	}
	return false
}

func (c *fakePinpointClient) ScheduleJob(ctx context.Context, in *pinpoint.ScheduleJobRequest, opts ...grpc.CallOption) (*pinpoint.Job, error) {
	out := new(pinpoint.Job)
	out.Name = "jobs/legacy-4242"
	started_job := startedJob{
		Benchmark:     in.Job.GetTelemetryBenchmark().Benchmark,
		Configuration: in.Job.Config,
		Story:         in.Job.GetTelemetryBenchmark().GetStory(),
	}
	if in.Job.GetTelemetryBenchmark().GetStoryTags() != nil {
		started_job.StoryTags = in.Job.GetTelemetryBenchmark().GetStoryTags().StoryTags
	} else {
		started_job.StoryTags = []string{}
	}
	c.Jobs = append(c.Jobs, started_job)
	return out, nil
}

func (c *fakePinpointClient) GetJob(ctx context.Context, in *pinpoint.GetJobRequest, opts ...grpc.CallOption) (*pinpoint.Job, error) {
	return nil, nil
}

func (c *fakePinpointClient) ListJobs(ctx context.Context, in *pinpoint.ListJobsRequest, opts ...grpc.CallOption) (*pinpoint.ListJobsResponse, error) {
	return nil, nil
}

func (c *fakePinpointClient) CancelJob(ctx context.Context, in *pinpoint.CancelJobRequest, opts ...grpc.CallOption) (*pinpoint.Job, error) {
	return nil, nil
}

func TestBatchPresetKickoff(t *testing.T) {
	Convey("Test kickoff, no flags", t, func() {
		batch_experiments := []telemetryBatchExperiment{
			{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		c := &fakePinpointClient{}
		var wg sync.WaitGroup
		errC := make(chan error)
		runBatchJob(&runner, &wg, errC, nil, c, "", batch_experiments, &experiment, "", "", []string{}, []string{})
		wg.Wait()
		expected := []startedJob{
			{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "msA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "",
				StoryTags:     []string{"tagA", "tagB"},
			},
		}
		So(cmp.Equal(c.Jobs, expected, cmpopts.SortSlices(less)), ShouldBeTrue)
	})

	Convey("Test kickoff, configuration override", t, func() {
		batch_experiments := []telemetryBatchExperiment{
			{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		c := &fakePinpointClient{}
		var wg sync.WaitGroup
		errC := make(chan error)
		runBatchJob(&runner, &wg, errC, nil, c, "", batch_experiments, &experiment, "chromeos", "", []string{}, []string{})
		wg.Wait()
		expected := []startedJob{
			{
				Benchmark:     "desktop",
				Configuration: "chromeos",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "chromeos",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "chromeos",
				Story:         "msA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "chromeos",
				Story:         "",
				StoryTags:     []string{"tagA", "tagB"},
			},
		}
		So(cmp.Equal(c.Jobs, expected, cmpopts.SortSlices(less)), ShouldBeTrue)
	})

	Convey("Test kickoff, story override", t, func() {
		batch_experiments := []telemetryBatchExperiment{
			{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		c := &fakePinpointClient{}
		var wg sync.WaitGroup
		errC := make(chan error)
		runBatchJob(&runner, &wg, errC, nil, c, "", batch_experiments, &experiment, "", "testOverride", []string{}, []string{})
		wg.Wait()
		expected := []startedJob{
			{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "testOverride",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "testOverride",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "testOverride",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "",
				StoryTags:     []string{"tagA", "tagB"},
			},
		}
		So(cmp.Equal(c.Jobs, expected, cmpopts.SortSlices(less)), ShouldBeTrue)
	})

	Convey("Test kickoff, storyTags override", t, func() {
		batch_experiments := []telemetryBatchExperiment{
			{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		c := &fakePinpointClient{}
		var wg sync.WaitGroup
		errC := make(chan error)
		runBatchJob(&runner, &wg, errC, nil, c, "", batch_experiments, &experiment, "", "", []string{"overrideA", "overrideB"}, []string{})
		wg.Wait()
		expected := []startedJob{
			{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "",
				StoryTags:     []string{"overrideA", "overrideB"},
			},
			{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "",
				StoryTags:     []string{"overrideA", "overrideB"},
			},
			{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "msA",
				StoryTags:     []string{},
			},
			{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "",
				StoryTags:     []string{"overrideA", "overrideB"},
			},
		}
		So(cmp.Equal(c.Jobs, expected, cmpopts.SortSlices(less)), ShouldBeTrue)
	})
}
