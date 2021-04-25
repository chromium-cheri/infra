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
	"infra/chromeperf/pinpoint"
	"io/ioutil"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/prototext"
)

type batchExperimentTelemetryAnalyze struct {
	experimentBaseRun
	cfg_filename, jobs_filename string
}

func cmdBatchTelemetryExperimentAnalyze(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "batchexperiment-telemetry-analyze <--cfg-filename> <--jobs-filename>",
		ShortDesc: "Analyzes a set of Telemetry experiments.",
		LongDesc: text.Doc(`

		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &batchExperimentTelemetryAnalyze{}
		}),
	}
}

func (e *batchExperimentTelemetryRun) RegisterFlags(p Param) {
	e.experimentBaseRun.RegisterFlags(p)
	e.Flags.StringVar(&e.cfg_filename, "cfg-filename", "", text.Doc(`
		The same config file used for batchexperiment-telemetry-run.
		The set of metrics and summary statistics defined for each benchmark are
		utilized to generate a report. An attempt will be made to generate a report for
		each benchmark + device cfg + story listed in the jobs file, so long as benchmark
		appears in this file.
	`))
	e.Flags.StringVar(&e.jobs_filename, "jobs-filename", "", text.Doc(`
		The set of Pinpoint jobs to analyze, generating the set of metrics and statistics
		specified in the cfg file.
	`))
}

type TestCase struct {

}

func (e *batchExperimentTelemetryRun) Run(ctx context.Context, a subcommands.Application, args []string) error {
	cfgfile, err := ioutil.ReadFile(e.cfg_filename)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.cfg_filename, err).Err()
	}
	var cfg_set pinpoint.RunConfigSet
	err = prototext.Unmarshal(cfgfile, &cfg_set)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.cfg_filename, err).Err()
	}

	jobsfile, err := ioutil.ReadFile(e.jobs_filename)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.jobs_filename, err).Err()
	}
	var job_proto pinpoint.BatchJobSet
	err = prototext.Unmarshal(jobsfile, &job_proto)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.jobs_filename, err).Err()
	}

	// Import all of the run jobs into a map
	// map[benchmark]
	var jobs map[]string

	/*
		for _, config := range cfg_set.GetConfigs() {
			benchmark := config.Benchmark

		} */
}
