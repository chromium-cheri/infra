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
	"os"
	"path/filepath"
	"time"

	"infra/chromeperf/pinpoint"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"gopkg.in/yaml.v2"
)

type BatchExperiment struct {
	Benchmark     string   `yaml:"benchmark"`
	Configs       []string `yaml:"configs"`
	Stories       []string `yaml:"stories,omitempty"`
	StoryTags     []string `yaml:"story_tags,omitempty"`
	GroupingLabel string   `yaml:"grouping_label"`
	ExtraArgs     []string `yaml:"extra_args"`
}

type BatchExperimentSet struct {
	BatchExperiments []BatchExperiment `yaml:"batch_experiment"`
}

type batchExperimentTelemetryStart struct {
	experimentBaseRun
	batch_config, job_output_dir string
	quantify_noise               bool
}

func cmdBatchExperimentTelemetryStart(p Param) *subcommands.Command {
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
			    --config=...

		Applying non-chromium/src patches:
			batchexperiment-telemetry-start -project=v8 ...
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &batchExperimentTelemetryStart{}
		}),
	}
}

func (e *batchExperimentTelemetryStart) RegisterFlags(p Param) {
	e.experimentBaseRun.RegisterFlags(p)
	e.Flags.StringVar(&e.batch_config, "batch-config", "", text.Doc(`
		A txtproto describing the set of device + benchmark + story combinations to be run.
		See ../pinpoint.proto:RunConfig for more information.
	`))
}

func (e *batchExperimentTelemetryStart) runJob(ctx context.Context,
	c pinpoint.PinpointClient,
	experiment *pinpoint.Experiment,
	bot_config, benchmark, story string, storyTags []string, batchID string) error {
	// TODO: Incorporate BatchID
	// TODO: Incorporate ability to run more iterations
	_, err := e.ExecuteTelemetryJob(ctx, c, experiment,
		bot_config, benchmark, "", story, storyTags, e.Flags.Args())
	return err
}

func (e *batchExperimentTelemetryStart) Run(ctx context.Context, a subcommands.Application, args []string) error {
	if len(e.batch_config) == 0 {
		e.GetFlags().Usage()
		return errors.Reason("--batch-config must be set!").Err()
	}

	configfile, err := os.Open(e.batch_config)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.batch_config, err).Err()
	}
	/*var run_config_set pinpoint.RunConfigSet
	err = prototext.Unmarshal(configfile, &run_config_set)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.batch_config, err).Err()
	} */

	run_config_set := &BatchExperimentSet{}
	d := yaml.NewDecoder(configfile)
	d.SetStrict(true)
	if err := d.Decode(run_config_set); err != nil {
		return errors.Annotate(err, "failed loading presets").Err()
	}

	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	base_filename := filepath.Join(e.resultsDir, time.Now().Format("20060102_150405"))
	outfile_proto, err := os.Create(base_filename + "_batch_jobs.textproto")
	if err != nil {
		return errors.Reason("Unable to create file in %s: %v", e.job_output_dir, err).Err()
	}
	fmt.Println("Saving Batch Job ID + Job Configuration to:\n", outfile_proto.Name())

	// TODO:
	// Generate BatchID
	batch_id := "424242"

	/*
		batch_run := &pinpoint.BatchRun{
			Config:     &run_config_set,
			Id:         batch_id,
			Experiment: e.GetExperiment(),
		}
		outproto, err := prototext.Marshal(batch_run)
		outfile_proto.Write(outproto)
		outfile_proto.Close() */

	for _, config := range run_config_set.BatchExperiments {
		for _, bot_config := range config.Configs {
			for _, story := range config.Stories {
				err = e.runJob(ctx, c, e.GetExperiment(),
					bot_config, config.Benchmark, story, []string{}, batch_id)
				if err != nil {
					return errors.Reason("Unable to start A/B job: %v", err).Err()
				}
			}
			if len(config.StoryTags) > 0 {
				err = e.runJob(ctx, c, e.GetExperiment(),
					bot_config, config.Benchmark, "", config.StoryTags, batch_id)
				if err != nil {
					return errors.Reason("Unable to start A/B job: %v", err).Err()
				}
			}
		}
	}

	// Wait on BatchID + Download (not yet implemented)
	/*
		j, err = e.waitForJobMixin.waitForJob(ctx, c, j)
		if err != nil {
			return err, out
		}
		return e.downloadResultsMixin.doDownloadResults(ctx, j), out
	*/

	return nil
}
