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

package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"google.golang.org/protobuf/encoding/prototext"

	"github.com/maruel/subcommands"

	"infra/chromeperf/pinpoint"
)

type experimentTelemetryRun struct {
	experimentRun
	benchmark, story, storyTags, measurement, extraArgs string
}

var experimentTelemetryCmd = &subcommands.Command{
	UsageLine: "telemetry <options>",
	ShortDesc: "starts a telemetry a/b experiment",
	LongDesc:  "Starts an A/B experiment between two builds (a base and experiment) generating results.",
	CommandRun: func() subcommands.CommandRun {
		e := &experimentTelemetryRun{}
		e.experimentRun.Init()
		e.Flags.StringVar(&e.benchmark, "benchmark", "", "the telemetry benchmark")
		e.Flags.StringVar(&e.story, "story", "", "the specific story to run, mutually exclusive with -story-tags")
		e.Flags.StringVar(&e.storyTags, "story-tags", "", "a comma-separated list of telemetry story tags, mutually exclsive with -story")
		e.Flags.StringVar(&e.measurement, "measurement", "", "the measurement to pick out, when empty defaults to all measurements produced by the benchmark (optional)")
		e.Flags.StringVar(&e.extraArgs, "extra-args", "", "a comma-separated list of extra arguments for the Telemetry runner")
		return e
	},
}

const chromiumGitilesHost = "chromium.googlesource.com"
const chromiumGerritHost = "chromium-review.googlesource.com"
const chromiumGerritProject = "chromium/src"
const chromiumGitilesProject = "chromium/src"

func (e *experimentTelemetryRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if (len(e.story) == 0 && len(e.storyTags) == 0) || (len(e.story) > 0 && len(e.storyTags) > 0) {
		log.Printf("ERROR: Pick one of -story or -story-tags")
		return 1
	}
	ctx := context.Background()
	tb := &pinpoint.TelemetryBenchmark{
		Benchmark:   e.benchmark,
		Measurement: e.measurement,
	}
	if len(e.story) > 0 {
		tb.StorySelection = &pinpoint.TelemetryBenchmark_Story{
			Story: e.story,
		}
	}
	if len(e.storyTags) > 0 {
		tb.StorySelection = &pinpoint.TelemetryBenchmark_StoryTags{
			StoryTags: &pinpoint.TelemetryBenchmark_StoryTagList{
				StoryTags: strings.Split(e.storyTags, ","),
			},
		}
	}
	c, err := a.(experimentApp).pinpointClientFactory.NewClient(ctx)
	if err != nil {
		log.Printf("ERROR: Failed to create a Pinpoint client: %s", err)
		return 1
	}
	js := &pinpoint.JobSpec{
		ComparisonMode: pinpoint.JobSpec_PERFORMANCE,
		Config:         e.configuration,

		// This is hard-coded for Chromium Telemetry.
		Target: "performance_test_suite",
		JobKind: &pinpoint.JobSpec_Experiment{
			Experiment: &pinpoint.Experiment{
				BaseCommit: &pinpoint.GitilesCommit{
					Host:    chromiumGitilesHost,
					Project: chromiumGitilesProject,
					GitHash: e.baseCommit,
				},
				ExperimentPatch: &pinpoint.GerritChange{
					Host:     chromiumGerritHost,
					Project:  chromiumGerritProject,
					Change:   e.expPatch,
					Patchset: e.expPatchSet,
				},
			},
		},
		Arguments: &pinpoint.JobSpec_TelemetryBenchmark{
			TelemetryBenchmark: tb,
		},
	}
	exp := js.GetExperiment()

	if e.basePatch != -1 {
		exp.BasePatch = &pinpoint.GerritChange{
			Host:     chromiumGerritHost,
			Project:  chromiumGerritProject,
			Change:   e.basePatch,
			Patchset: e.basePatchSet,
		}
	}
	if e.expPatch != -1 {
		exp.ExperimentCommit = &pinpoint.GitilesCommit{
			Host:    chromiumGitilesHost,
			Project: chromiumGitilesProject,
			GitHash: e.expCommit,
		}
	}
	j, err := c.ScheduleJob(ctx, &pinpoint.ScheduleJobRequest{Job: js})
	if err != nil {
		log.Printf("ERROR: Failed: %s", err)
		return 1
	}
	fmt.Fprintf(a.GetOut(), "Job: %s", prototext.Format(j))
	return 0
}
