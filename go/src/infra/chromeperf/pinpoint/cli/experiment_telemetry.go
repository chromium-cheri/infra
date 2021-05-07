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
	"sync"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/common/logging"
)

type experimentTelemetryRun struct {
	experimentBaseRun
	benchmark, measurement string
	stories, storyTags     []string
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
						- ...

		For a set of tests:

			presets:
			  <many_run_name>:
			  	telemetry_batch_experiment:
					- benchmark: ...
				      configs:
					    - cfg1
						- cfg2
					  stories:
					    - story1
						- story2
					  story_tags:
					    - tag1
						- tag2
					  extra_args:
					    - ...
					- benchmark: ...
					  configs: [ ... ]
					  stories: [ ... ]
					  story_tags: [ ... ]
					  extra_args: [ ... ]
					- ...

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
	e.Flags.Var(flag.CommaList(&e.stories), "stories", text.Doc(`
		See "story".
	`))
	e.Flags.Var(e.Flags.Lookup("stories").Value, "story", text.Doc(`
		A story (or comma-separated list of stories) to run.
	`))
	e.Flags.Var(flag.CommaList(&e.storyTags), "story-tags", text.Doc(`
		A comma-separated list of telemetry story tags.
	`))
	e.Flags.StringVar(&e.measurement, "measurement", "", text.Doc(`
		The measurement to pick out.
		When empty defaults to all measurements produced by the benchmark (optional).
	`))
}

// Generates the set of jobs to be run from a preset and CLI flags
func getTelemetryBatchExperiment(e *experimentTelemetryRun,
	ctx context.Context,
	p preset) ([]telemetryBatchExperiment, error) {
	var batch_experiments []telemetryBatchExperiment
	if p.TelemetryBatchExperiment != nil {
		batch_experiments = *p.TelemetryBatchExperiment
	} else if p.TelemetryExperiment != nil {
		single_experiment := telemetryBatchExperiment{
			Benchmark:   p.TelemetryExperiment.Benchmark,
			Configs:     []string{p.TelemetryExperiment.Config},
			Measurement: p.TelemetryExperiment.Measurement,
			ExtraArgs:   p.TelemetryExperiment.ExtraArgs,
		}
		if len(p.TelemetryExperiment.StorySelection.Story) > 0 {
			single_experiment.Stories = []string{p.TelemetryExperiment.StorySelection.Story}
		} else if len(p.TelemetryExperiment.StorySelection.StoryTags) > 0 {
			single_experiment.StoryTags = p.TelemetryExperiment.StorySelection.StoryTags
		}
		batch_experiments = []telemetryBatchExperiment{single_experiment}
	} else {
		// This single entry will be populated by applyFlags
		batch_experiments = make([]telemetryBatchExperiment, 1)
	}
	extra_args := e.Flags.Args()
	applyFlags(e, &batch_experiments, extra_args)
	return batch_experiments, nil
}

func applyFlags(e *experimentTelemetryRun,
	batch_experiments *[]telemetryBatchExperiment,
	extraArgs []string) {
	for i := range *batch_experiments {
		if len(e.configurations) > 0 {
			(*batch_experiments)[i].Configs = e.configurations
		}
		if len(e.stories) > 0 {
			(*batch_experiments)[i].Stories = e.stories
		}
		if len(e.storyTags) > 0 {
			(*batch_experiments)[i].StoryTags = e.storyTags
		}
		if len(e.measurement) > 0 {
			(*batch_experiments)[i].Measurement = e.measurement
		}
		if len(e.benchmark) > 0 {
			(*batch_experiments)[i].Benchmark = e.benchmark
		}
		if len(extraArgs) > 0 {
			(*batch_experiments)[i].ExtraArgs = extraArgs
		}
	}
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

func scheduleTelemetryJob(e *experimentTelemetryRun,
	wg *sync.WaitGroup,
	errC chan error,
	ctx context.Context,
	c pinpoint.PinpointClient,
	experiment *pinpoint.Experiment,
	bot_cfg, benchmark, measurement, story string,
	storyTags, extraArgs []string) {
	defer wg.Done()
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
		errC <- errors.Annotate(err, "failed to ScheduleJob").Err()
		return
	}
	jobURL, err := render.JobURL(j)
	if err != nil {
		errC <- err
		return
	}
	fmt.Printf("Pinpoint job scheduled: %s\n", jobURL)

	// Wait and download all jobs
	j, err = e.waitForJobMixin.waitForJob(ctx, c, j)
	if err != nil {
		errC <- err
		return
	}
	err = e.downloadResultsMixin.doDownloadResults(ctx, j)
	if err != nil {
		errC <- err
		return
	}
}

func runBatchJob(e *experimentTelemetryRun,
	wg *sync.WaitGroup,
	errC chan error,
	ctx context.Context,
	c pinpoint.PinpointClient,
	batch_id string,
	batch_experiments []telemetryBatchExperiment,
	experiment *pinpoint.Experiment) {
	for _, config := range batch_experiments {
		for _, bot_config := range config.Configs {
			for _, story := range config.Stories {
				wg.Add(1)
				go scheduleTelemetryJob(e, wg, errC, ctx, c, experiment,
					bot_config, config.Benchmark, config.Measurement, story,
					[]string{}, config.ExtraArgs) // TODO: Add BatchID
			}
			if len(config.StoryTags) > 0 {
				wg.Add(1)
				go scheduleTelemetryJob(e, wg, errC, ctx, c, experiment,
					bot_config, config.Benchmark, config.Measurement, "",
					config.StoryTags, config.ExtraArgs) // TODO: Add BatchID
			}
		}
	}
}

func handleErrors(ctx context.Context, wg *sync.WaitGroup, errC chan error) {
	defer wg.Done()
	for err := range errC {
		logging.Warningf(ctx, "Error: %s", err)
	}
}

func (e *experimentTelemetryRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	p, err := e.getPreset(ctx)
	if err != nil {
		return errors.Annotate(err, "unable to load preset").Err()
	}

	batch_experiments, err := getTelemetryBatchExperiment(e, ctx, p)
	if err != nil {
		return err
	}
	experiment := getExperiment(e)
	batch_id := uuid.New().String()
	fmt.Printf("Created job batch: %s\n", batch_id)

	// Start all job(s)
	var wg_errs sync.WaitGroup
	errC := make(chan error)
	wg_errs.Add(1)
	go handleErrors(ctx, &wg_errs, errC)

	var wg_jobs sync.WaitGroup
	runBatchJob(e, &wg_jobs, errC, ctx, c, batch_id,
		batch_experiments, experiment)
	wg_jobs.Wait()

	close(errC)
	wg_errs.Wait()

	return nil
}
