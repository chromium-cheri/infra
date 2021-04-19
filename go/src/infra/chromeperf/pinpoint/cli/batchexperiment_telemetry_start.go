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
	"io/ioutil"

	"infra/chromeperf/pinpoint"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/prototext"
)

type batchExperimentTelemetryRun struct {
	experimentBaseRun
	cfg, job_output string
	quantify_noise  bool
}

func cmdBatchTelemetryExperiment(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "batchexperiment-telemetry-start <-flag...> -- <extra telemetry args>",
		ShortDesc: "Starts a set of Telemetry experiments, as specified in a cfg .textproto",
		LongDesc: text.Doc(`
		experiment-telemetry-start schedules a set of A/B experiments between two builds (a
		base and experiment), outputting a set of results links to another textproto. 
		This can then be used to generate a summary visualization with batchexperiment-telemetry-analyze.
		The extra telemetry arguments are passed to the invocation of the benchmark runner as-is. 
		To differentiate flags for the subcommand, you can use '--':
		
		batchexperiment-telemetry-start ... -- --enable_features ...
		
		The extra telemetry args will be treated as a space-separated list.
		
		Comparing at different commits:
			batchexperiment-telemetry-start -base-commit <...> -exp-commit <...> \
			    --cfg=... --job-output=... [--quantify-noise]
			
		Applying non-chromium/src patches:
			batchexperiment-telemetry-start -project=v8 ...
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &batchExperimentTelemetryRun{}
		}),
	}
}

func (e *batchExperimentTelemetryRun) RegisterFlags(p Param) {
	e.experimentBaseRun.RegisterFlags(p)
	e.Flags.StringVar(&e.cfg, "cfg", "", text.Doc(`
		A txtproto describing the set of device + benchmark + story combinations to be run.
		See ../pinpoint.proto:RunConfig for more information.
	`))
	e.Flags.StringVar(&e.job_output, "job-output", "", text.Doc(`
		The file to output the set of jobs kicked off.
	`))
	e.Flags.BoolVar(&e.quantify_noise, "quantify-noise", true, text.Doc(`
	    If true, run A/A and B/B tests.
	`))
}

func (e *batchExperimentTelemetryRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	if len(e.cfg) == 0 || len(e.job_output) == 0 {
		e.GetFlags().Usage()
		return errors.Reason("--cfg and --job-output must be set!").Err()
	}

	cfgfile, err := ioutil.ReadFile(e.cfg)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.cfg, err).Err()
	}
	var rcs pinpoint.RunConfigSet
	run_config := prototext.Unmarshal(cfgfile, &rcs)

	return errors.Reason("Done!").Err()
	/*
		if (len(e.story) == 0 && len(e.storyTags) == 0) || (len(e.story) > 0 && len(e.storyTags) > 0) {
			e.GetFlags().Usage()
			return errors.Reason("pick one of -story or -story-tags").Err()
		}
		c, err := e.pinpointClient(ctx)
		if err != nil {
			return errors.Annotate(err, "failed to create a Pinpoint client").Err()
		}

		js := &pinpoint.JobSpec{
			ComparisonMode: pinpoint.JobSpec_PERFORMANCE,
			Config:         e.configuration,

			// This is hard-coded for Chromium Telemetry.
			Target: "performance_test_suite",
			JobKind: &pinpoint.JobSpec_Experiment{
				Experiment: &pinpoint.Experiment{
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
				},
			},
			Arguments: &pinpoint.JobSpec_TelemetryBenchmark{
				TelemetryBenchmark: newTelemetryBenchmark(
					e.benchmark, e.measurement, e.story, e.storyTags, e.Flags.Args()),
			},
		}
		exp := js.GetExperiment()

		if e.issue.issueID != 0 {
			js.MonorailIssue = &pinpoint.MonorailIssue{
				Project: e.issue.project,
				IssueId: e.issue.issueID,
			}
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
		j, err := c.ScheduleJob(ctx, &pinpoint.ScheduleJobRequest{Job: js})
		if err != nil {
			return errors.Annotate(err, "failed to ScheduleJob").Err()
		}
		jobURL, err := legacyJobURL(j)
		var out string
		if err != nil {
			logging.Errorf(ctx, "ERROR: %s", err)
			out = prototext.Format(j)
		} else {
			out = jobURL
		}
		fmt.Fprintf(a.GetOut(), "Pinpoint job scheduled: %s\n", out)
		j, err = e.waitForJobMixin.waitForJob(ctx, c, j, a.GetOut())
		if err != nil {
			return err
		}
		return e.downloadResultsMixin.doDownloadResults(ctx, j) */
}
