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
	"fmt"
	"infra/chromeperf/pinpoint"
	"infra/chromeperf/pinpoint/cli/render"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/encoding/prototext"
)

type experimentTelemetryRun struct {
	experimentBaseRun
	benchmark, story, measurement string
	storyTags                     []string
}

func cmdTelemetryExperiment(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "experiment-telemetry-start <-flag...> -- <extra telemetry args>",
		ShortDesc: "starts a telemetry a/b experiment",
		LongDesc: text.Doc(`
		experiment-telemetry-start schedules an A/B experiment between two
		builds (a base and experiment) generating results. Alternatively, a set
		of A/B experiments can be kicked off using a preset (see below). The extra
		telemetry arguments are passed to the invocation of the benchmark
		runner as-is.  To differentiate flags for the subcommand, you can use
		'--':

		experiment-telemetry-start -benchmark=... -- --enable_features ...

		The extra telemetry args will be treated as a space-separated list.

		Comparing at different commits:
			experiment-telemetry-start -benchmark=... -base-commit <...> -exp-commit <...>

		Applying non-chromium/src patches:
			experiment-telemetry-start -project=v8 ...

		Waiting for and downloading results:
			experiment-telemetry-start -benchmark=... -wait -download-results

		PRESETS

		You can define pre-set configuration options in a YAML file which
		follows the given structure:

		For a single test:

			presets:
			  <single_run_name>:
			    telemetry_experiment:
					config: ...
					story_selection:
						story: ...  # or story_tags: [ ... ]
					benchmark: ...
					measurement: ...
					extra_args:
						- "..."

		For a set of tests:

			presets:
			  <multiple_run_name>:
			  	telemetry_batch_experiment:
					- benchmark: ...
				      configs: [ ... ]
					  stories: [ ... ]
					  story_tags: [ ... ]
					  extra_args: [ ... ]
					- benchmark: ...
					  configs: [ ... ]
					  stories: [ ... ]
					  story_tags: [ ... ]
					  extra_args: [ ... ]

		The cross product is taken of each benchmark + config + (story or story tags) combination.

		To use a preset, provide the following:
		- A preset file, via --presets_file, or via one of the convinience methods described in
		  https://source.chromium.org/chromium/infra/infra/+/master:go/src/infra/chromeperf/doc/pinpoint/cli/job-presets.md
		- The preset name via the --preset flag
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &experimentTelemetryRun{}
		}),
	}
}

func (e *experimentTelemetryRun) RegisterFlags(p Param) {
	e.experimentBaseRun.RegisterFlags(p)
	e.Flags.StringVar(&e.benchmark, "benchmark", "", text.Doc(`
		A telemetry benchmark.
	`))
	e.Flags.StringVar(&e.story, "story", "", text.Doc(`
		A story to run.
		Mutually exclusive with -story-tags.
	`))
	e.Flags.Var(flag.CommaList(&e.storyTags), "story-tags", text.Doc(`
		A comma-separated list of telemetry story tags.
		Mutually exclusive with -story.
	`))
	e.Flags.StringVar(&e.measurement, "measurement", "", text.Doc(`
		The measurement to pick out.
		When empty defaults to all measurements produced by the benchmark (optional).
	`))
}

func getExperiment(e *experimentTelemetryRun) *pinpoint.Experiment {
	exp := pinpoint.Experiment{
		BaseCommit: &pinpoint.GitilesCommit{
			Host:    e.gitilesHost,
			Project: e.repository,
			GitHash: e.baseCommit,
		},
		ExperimentCommit: &pinpoint.GitilesCommit{
			Host:    e.gitilesHost,
			Project: e.repository,
			GitHash: e.expCommit,
		},
	}
	if e.baseCL.clNum > 0 {
		exp.BasePatch = &pinpoint.GerritChange{
			Host:     e.gerritHost,
			Project:  e.repository,
			Change:   e.baseCL.clNum,
			Patchset: e.baseCL.patchSet,
		}
	}
	if e.expCL.clNum > 0 {
		exp.ExperimentPatch = &pinpoint.GerritChange{
			Host:     e.gerritHost,
			Project:  e.repository,
			Change:   e.expCL.clNum,
			Patchset: e.expCL.patchSet,
		}
	}
	return &exp
}

func newTelemetryBenchmark(benchmark, measurement, story string,
	storyTags, extraArgs []string) *pinpoint.TelemetryBenchmark {
	tb := &pinpoint.TelemetryBenchmark{
		Benchmark:   benchmark,
		Measurement: measurement,
	}
	if len(story) > 0 {
		tb.StorySelection = &pinpoint.TelemetryBenchmark_Story{
			Story: story,
		}
	}
	if len(storyTags) > 0 {
		tb.StorySelection = &pinpoint.TelemetryBenchmark_StoryTags{
			StoryTags: &pinpoint.TelemetryBenchmark_StoryTagList{
				StoryTags: storyTags,
			},
		}
	}
	tb.ExtraArgs = extraArgs
	return tb
}

func executeTelemetryJob(e *experimentTelemetryRun,
	ctx context.Context,
	c pinpoint.PinpointClient,
	experiment *pinpoint.Experiment,
	bot_cfg, benchmark, measurement, story string,
	storyTags, extraArgs []string) (*pinpoint.Job, error) {
	js := &pinpoint.JobSpec{
		ComparisonMode: pinpoint.JobSpec_PERFORMANCE,
		Config:         bot_cfg,

		// This is hard-coded for Chromium Telemetry.
		Target: "performance_test_suite",
		JobKind: &pinpoint.JobSpec_Experiment{
			Experiment: experiment,
		},
		Arguments: &pinpoint.JobSpec_TelemetryBenchmark{
			TelemetryBenchmark: newTelemetryBenchmark(
				benchmark, measurement, story, storyTags, extraArgs),
		},
	}

	if e.issue.issueID != 0 {
		js.MonorailIssue = &pinpoint.MonorailIssue{
			Project: e.issue.project,
			IssueId: e.issue.issueID,
		}
	}
	j, err := c.ScheduleJob(ctx, &pinpoint.ScheduleJobRequest{Job: js})
	if err != nil {
		return nil, errors.Annotate(err, "failed to ScheduleJob").Err()
	}
	jobURL, err := render.JobURL(j)
	var out string
	if err != nil {
		logging.Errorf(ctx, "ERROR: %s", err)
		out = prototext.Format(j)
	} else {
		out = jobURL
	}
	fmt.Printf("Pinpoint job scheduled: %s\n", out)
	return j, nil
}

func runSingleJob(e *experimentTelemetryRun,
	ctx context.Context,
	c pinpoint.PinpointClient,
	experiment *pinpoint.Experiment,
	flag_configuration, flag_benchmark, flag_story, flag_measurement string,
	flag_storyTags, extraArgs []string) (*pinpoint.Job, error) {
	return executeTelemetryJob(e, ctx, c, experiment,
		flag_configuration, flag_benchmark, flag_measurement,
		flag_story, flag_storyTags, extraArgs)
}

func runBatchJob(e *experimentTelemetryRun,
	ctx context.Context,
	c pinpoint.PinpointClient,
	batch_experiments []telemetryBatchExperiment,
	experiment *pinpoint.Experiment,
	flag_configuration, flag_story string,
	flag_storyTags, extraArgs []string) (string, error) {

	batch_id := uuid.New().String()
	fmt.Println("Created the following job batch: ", batch_id)

	for _, config := range batch_experiments {
		bot_configs := config.Configs
		if len(flag_configuration) > 0 {
			bot_configs = []string{flag_configuration}
		}
		for _, bot_config := range bot_configs {
			stories := config.Stories
			if len(flag_story) > 0 {
				stories = []string{flag_story}
			}
			for _, story := range stories {
				_, err := executeTelemetryJob(e, ctx, c, experiment,
					bot_config, config.Benchmark, "", story, []string{},
					extraArgs) // TODO: Add BatchID
				if err != nil {
					return batch_id, errors.Reason("Unable to start A/B job: %v", err).Err()
				}
			}
			story_tags := config.StoryTags
			if len(flag_storyTags) > 0 {
				story_tags = flag_storyTags
			}
			if len(story_tags) > 0 {
				_, err := executeTelemetryJob(e, ctx, c, experiment,
					bot_config, config.Benchmark, "", "", story_tags,
					extraArgs) // TODO: Add BatchID
				if err != nil {
					return batch_id, errors.Reason("Unable to start A/B job: %v", err).Err()
				}
			}
		}
	}
	return batch_id, nil
}

func (e *experimentTelemetryRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	p, err := e.getPreset(ctx)
	if err != nil {
		logging.Warningf(ctx, "unable to load preset: %s", err)
	}
	// Try loading from the preset if both -story and -story_tags are empty.
	if len(e.story) == 0 && len(e.storyTags) == 0 && p.TelemetryExperiment != nil {
		if p.TelemetryExperiment.StorySelection.Story != "" {
			e.story = p.TelemetryExperiment.StorySelection.Story
		} else if len(p.TelemetryExperiment.StorySelection.StoryTags) > 0 {
			e.storyTags = p.TelemetryExperiment.StorySelection.StoryTags
		}
	}

	if ((len(e.story) > 0 && len(e.storyTags) > 0) || (len(e.story) == 0 && len(e.storyTags) == 0)) && p.TelemetryBatchExperiment == nil {
		e.GetFlags().Usage()
		return errors.Reason("pick one of -story or -story-tags").Err()
	}

	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	// Use the presets if any of the Telemetry-specific flags aren't set.
	if p.TelemetryExperiment != nil {
		if e.benchmark == "" {
			e.benchmark = p.TelemetryExperiment.Benchmark
		}
		if e.configuration == "" {
			e.configuration = p.TelemetryExperiment.Config
		}
	}

	extraArgs := e.Flags.Args()
	if len(extraArgs) == 0 && p.TelemetryExperiment != nil {
		extraArgs = p.TelemetryExperiment.ExtraArgs
	}

	experiment := getExperiment(e)
	if p.TelemetryBatchExperiment == nil {
		j, err := runSingleJob(e, ctx, c, experiment,
			e.configuration, e.benchmark, e.story, e.measurement, e.storyTags, extraArgs)
		if err != nil {
			return err
		}
		j, err = e.waitForJobMixin.waitForJob(ctx, c, j)
		if err != nil {
			return err
		}
		return e.downloadResultsMixin.doDownloadResults(ctx, j)
	} else {
		batch_id, err := runBatchJob(e, ctx, c, *p.TelemetryBatchExperiment, experiment,
			e.configuration, e.story, e.storyTags, extraArgs)
		fmt.Println("Created the following job batch: ", batch_id)
		if err != nil {
			return err
		}
		return nil
		// Wait on BatchID + Download (not yet implemented)
		/*
			j, err = e.waitForJobMixin.waitForJob(ctx, c, j)
			if err != nil {
				return err, out
			}
			return e.downloadResultsMixin.doDownloadResults(ctx, j), out
		*/
	}
}
