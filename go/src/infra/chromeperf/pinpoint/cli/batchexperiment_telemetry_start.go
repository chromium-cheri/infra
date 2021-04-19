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
	"io/ioutil"
	"os"

	"github.com/golang/protobuf/proto"

	"infra/chromeperf/pinpoint"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/prototext"
)

type batchExperimentTelemetryRun struct {
	experimentBaseRun
	batch_cfg, job_output string
	quantify_noise        bool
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
	e.Flags.StringVar(&e.batch_cfg, "batch-cfg", "", text.Doc(`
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

func tempRunJob(experiment pinpoint.Experiment,
	bot_cfg, benchmark, story string,
	run_type pinpoint.RunType, jobs_run *pinpoint.BatchJobSet) {

	// Marshal and print Experiment and BatchJob protos

	batch_job := &pinpoint.BatchJob{
		Url:       "fakeurl",
		Type:      run_type,
		BotConfig: bot_cfg,
		Benchmark: benchmark,
		Story:     story,
	}
	jobs_run.Jobs = append(jobs_run.Jobs, batch_job)

	fmt.Printf(prototext.Format(&experiment))
	fmt.Printf(prototext.Format(batch_job))
	fmt.Printf("-----")
}

func (e *batchExperimentTelemetryRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	if len(e.batch_cfg) == 0 || len(e.job_output) == 0 {
		e.GetFlags().Usage()
		return errors.Reason("--batch-cfg and --job-output must be set!").Err()
	}

	cfgfile, err := ioutil.ReadFile(e.batch_cfg)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.batch_cfg, err).Err()
	}
	var run_config_set pinpoint.RunConfigSet
	err = prototext.Unmarshal(cfgfile, &run_config_set)

	experiment_ab := e.GetExperiment()
	experiment_aa := e.GetExperiment()
	experiment_aa.ExperimentCommit = proto.Clone(experiment_aa.BaseCommit).(*pinpoint.GitilesCommit)
	experiment_aa.ExperimentPatch = proto.Clone(experiment_aa.BasePatch).(*pinpoint.GerritChange)
	experiment_bb := e.GetExperiment()
	experiment_bb.BaseCommit = proto.Clone(experiment_aa.ExperimentCommit).(*pinpoint.GitilesCommit)
	experiment_bb.BasePatch = proto.Clone(experiment_aa.ExperimentPatch).(*pinpoint.GerritChange)

	outfile, err := os.Create(e.job_output)
	if err != nil {
		return errors.Reason("Unable to write to %s: %v", e.job_output, err).Err()
	}
	jobs_run := &pinpoint.BatchJobSet{
		Experiment: &experiment_ab,
	}

	for _, config := range run_config_set.GetConfigs() {
		for _, bot_config := range config.BotConfigs {
			for _, story := range config.Stories {
				if e.quantify_noise {
					tempRunJob(
						experiment_aa,
						bot_config, config.Benchmark, story, pinpoint.RunType_AA,
						jobs_run)
					tempRunJob(
						experiment_bb,
						bot_config, config.Benchmark, story, pinpoint.RunType_BB,
						jobs_run)
				}
				tempRunJob(
					experiment_ab,
					bot_config, config.Benchmark, story, pinpoint.RunType_AB,
					jobs_run)
			}
		}
	}

	outproto, err := prototext.Marshal(jobs_run)
	outfile.Write(outproto)
	outfile.Close()
	return errors.Reason("Done!").Err()
}
