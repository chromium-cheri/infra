// Copyright 2021 The Chromium Authors.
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
	"io/ioutil"
	"os"
	"path/filepath"
	"time"

	"github.com/golang/protobuf/proto"

	"infra/chromeperf/pinpoint"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/prototext"
)

type batchExperimentTelemetryRun struct {
	experimentBaseRun
	batch_config, job_output_dir string
	quantify_noise               bool
}

func cmdBatchTelemetryExperiment(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "batchexperiment-telemetry-start <-flag...> -- <extra telemetry args>",
		ShortDesc: "Starts a set of Telemetry experiments, as specified in a config .textproto",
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
			    --config=... --job-output-dir=... [--quantify-noise]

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
	e.Flags.StringVar(&e.batch_config, "batch-config", "", text.Doc(`
		A txtproto describing the set of device + benchmark + story combinations to be run.
		See ../pinpoint.proto:RunConfig for more information.
	`))
	e.Flags.StringVar(&e.job_output_dir, "job-output-dir", "", text.Doc(`
		The directory to output the set of jobs kicked off.
	`))
	e.Flags.BoolVar(&e.quantify_noise, "quantify-noise", true, text.Doc(`
	    If true, run A/A and B/B tests.
	`))
}

func (e *batchExperimentTelemetryRun) runJob(ctx context.Context,
	c pinpoint.PinpointClient,
	experiment *pinpoint.Experiment,
	bot_config, benchmark, story string,
	run_type pinpoint.RunType,
	batch_job *pinpoint.BatchJob, csv_outfile *os.File) error {

	err, run_url := e.ExecuteTelemetryJob(ctx, c, experiment,
		bot_config, benchmark, "", story, []string{}, e.Flags.Args())
	if err != nil {
		return err
	}

	// Marshal and print Experiment and BatchJob protos
	if run_type == pinpoint.RunType_AA {
		batch_job.UrlAa = run_url
	} else if run_type == pinpoint.RunType_BB {
		batch_job.UrlBb = run_url
	} else if run_type == pinpoint.RunType_AB {
		batch_job.UrlAb = run_url
	} else {
		return errors.Reason("Run type not implemented: %d", run_type).Err()
	}

	csv_outfile.WriteString(run_url + ",")
	csv_outfile.Sync() // File should contain all jobs that have been kicked off
	return nil
}

func (e *batchExperimentTelemetryRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	if len(e.batch_config) == 0 || len(e.job_output_dir) == 0 {
		e.GetFlags().Usage()
		return errors.Reason("--batch-config and --job-output must be set!").Err()
	}

	configfile, err := ioutil.ReadFile(e.batch_config)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.batch_config, err).Err()
	}
	var run_config_set pinpoint.RunConfigSet
	err = prototext.Unmarshal(configfile, &run_config_set)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.batch_config, err).Err()
	}

	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	base_filename := filepath.Join(e.job_output_dir, time.Now().Format("20060102_150405"))
	outfile_csv, err := os.Create(base_filename + "_jobs.csv")
	if err != nil {
		return errors.Reason("Unable to create file in %s: %v", e.job_output_dir, err).Err()
	}
	outfile_proto, err := os.Create(base_filename + "_jobs.textproto")
	if err != nil {
		return errors.Reason("Unable to create file in %s: %v", e.job_output_dir, err).Err()
	}
	fmt.Println("Saving generated jobs to the following files:\n",
		outfile_csv.Name(), "\n", outfile_proto.Name())

	outfile_csv.WriteString("Benchmark,Bot Config,Story,")
	if e.quantify_noise {
		outfile_csv.WriteString("A/A,B/B,")
	}
	outfile_csv.WriteString("A/B\n")

	experiment_ab := e.GetExperiment()
	experiment_aa := e.GetExperiment()
	experiment_aa.ExperimentCommit = proto.Clone(experiment_aa.BaseCommit).(*pinpoint.GitilesCommit)
	experiment_aa.ExperimentPatch = proto.Clone(experiment_aa.BasePatch).(*pinpoint.GerritChange)
	experiment_bb := e.GetExperiment()
	experiment_bb.BaseCommit = proto.Clone(experiment_bb.ExperimentCommit).(*pinpoint.GitilesCommit)
	experiment_bb.BasePatch = proto.Clone(experiment_bb.ExperimentPatch).(*pinpoint.GerritChange)

	jobs_run := &pinpoint.BatchJobSet{
		Experiment: experiment_ab,
	}

	for _, config := range run_config_set.GetConfigs() {
		for _, bot_config := range config.BotConfigs {
			for _, story := range config.Stories {
				outfile_csv.WriteString(
					fmt.Sprintf("%s,%s,%s,", config.Benchmark, bot_config, story))
				batch_job := &pinpoint.BatchJob{
					BotConfig: bot_config,
					Benchmark: config.Benchmark,
					Story:     story,
				}
				if e.quantify_noise {
					err = e.runJob(ctx, c,
						experiment_aa,
						bot_config, config.Benchmark, story,
						pinpoint.RunType_AA,
						batch_job, outfile_csv)
					if err != nil {
						return errors.Reason("Unable to start A/A job: %v", err).Err()
					}
					err = e.runJob(ctx, c,
						experiment_bb,
						bot_config, config.Benchmark, story,
						pinpoint.RunType_BB,
						batch_job, outfile_csv)
					if err != nil {
						return errors.Reason("Unable to start B/B job: %v", err).Err()
					}
				}
				err = e.runJob(ctx, c,
					experiment_ab,
					bot_config, config.Benchmark, story,
					pinpoint.RunType_AB,
					batch_job, outfile_csv)
				if err != nil {
					return errors.Reason("Unable to start A/B job: %v", err).Err()
				}
				jobs_run.Jobs = append(jobs_run.Jobs, batch_job)
				outfile_csv.WriteString("\n")
			}
		}
	}

	outproto, err := prototext.Marshal(jobs_run)
	outfile_proto.Write(outproto)
	outfile_proto.Close()
	return nil
}
