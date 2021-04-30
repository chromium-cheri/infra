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
	"reflect"
	"testing"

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
		batch := []telemetryBatchExperiment{
			telemetryBatchExperiment{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			telemetryBatchExperiment{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		// No CLI flag overrides
		c := &fakePinpointClient{}
		runner.runBatchJob(nil, c, batch, &experiment, "", "", []string{}, []string{})
		expected := []startedJob{
			startedJob{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "msA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "",
				StoryTags:     []string{"tagA", "tagB"},
			},
		}
		t.Log(c.Jobs)
		t.Log(expected)
		So(reflect.DeepEqual(c.Jobs, expected), ShouldBeTrue)
	})

	Convey("Test kickoff, configuration override", t, func() {
		batch := []telemetryBatchExperiment{
			telemetryBatchExperiment{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			telemetryBatchExperiment{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		// No CLI flag overrides
		c := &fakePinpointClient{}
		runner.runBatchJob(nil, c, batch, &experiment, "chromeos", "", []string{}, []string{})
		expected := []startedJob{
			startedJob{
				Benchmark:     "desktop",
				Configuration: "chromeos",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "chromeos",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "chromeos",
				Story:         "msA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "chromeos",
				Story:         "",
				StoryTags:     []string{"tagA", "tagB"},
			},
		}
		t.Log(c.Jobs)
		t.Log(expected)
		So(reflect.DeepEqual(c.Jobs, expected), ShouldBeTrue)
	})

	Convey("Test kickoff, story override", t, func() {
		batch := []telemetryBatchExperiment{
			telemetryBatchExperiment{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			telemetryBatchExperiment{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		// No CLI flag overrides
		c := &fakePinpointClient{}
		runner.runBatchJob(nil, c, batch, &experiment, "", "testOverride", []string{}, []string{})
		expected := []startedJob{
			startedJob{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "testOverride",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "testOverride",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "testOverride",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "",
				StoryTags:     []string{"tagA", "tagB"},
			},
		}
		t.Log(c.Jobs)
		t.Log(expected)
		So(reflect.DeepEqual(c.Jobs, expected), ShouldBeTrue)
	})

	Convey("Test kickoff, storyTags override", t, func() {
		batch := []telemetryBatchExperiment{
			telemetryBatchExperiment{
				Benchmark: "desktop",
				Configs:   []string{"linux", "win"},
				Stories:   []string{"dsA", "dsB"},
				StoryTags: []string{},
			},
			telemetryBatchExperiment{
				Benchmark: "mobile",
				Configs:   []string{"pixel"},
				Stories:   []string{"msA"},
				StoryTags: []string{"tagA", "tagB"},
			},
		}
		runner := experimentTelemetryRun{}
		experiment := pinpoint.Experiment{}

		// No CLI flag overrides
		c := &fakePinpointClient{}
		runner.runBatchJob(nil, c, batch, &experiment, "", "", []string{"overrideA", "overrideB"}, []string{})
		expected := []startedJob{
			startedJob{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "linux",
				Story:         "",
				StoryTags:     []string{"overrideA", "overrideB"},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "dsB",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "desktop",
				Configuration: "win",
				Story:         "",
				StoryTags:     []string{"overrideA", "overrideB"},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "msA",
				StoryTags:     []string{},
			},
			startedJob{
				Benchmark:     "mobile",
				Configuration: "pixel",
				Story:         "",
				StoryTags:     []string{"overrideA", "overrideB"},
			},
		}
		t.Log(c.Jobs)
		t.Log(expected)
		So(reflect.DeepEqual(c.Jobs, expected), ShouldBeTrue)
	})
}
