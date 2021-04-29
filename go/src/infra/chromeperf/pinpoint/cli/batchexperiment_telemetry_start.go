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

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"gopkg.in/yaml.v2"
)

type BatchExperiment struct {
	Benchmark string   `yaml:"benchmark"`
	Configs   []string `yaml:"configs"`
	Stories   []string `yaml:"stories,omitempty"`
	StoryTags []string `yaml:"story_tags,omitempty"`
	ExtraArgs []string `yaml:"extra_args"`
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
		UsageLine: "batchexperiment-telemetry-start <-flag...>",
		ShortDesc: "Starts a set of Telemetry experiments, as specified in a config .yaml",
		LongDesc: text.Doc(`
		batchexperiment-telemetry-start schedules a set of A/B experiments between two
		builds (a base and experiment). This generates a runID, which allows the user
		to wait on, download, and analyze the entire set.

		For each benchmark, the cross product of configs and [story + story_tag] is run.

		An example .yaml is as follows:

		batch_experiment:
			- benchmark: loading.desktop
				configs:
				  - linux-perf
				  - Win 7 Perf
				stories:
				  - AirBnB_warm
				  - ArsTechnica_warm
			- benchmark: system_health.common_mobile
				configs:
				  - android-pixel2-perf
				stories:
				  - browse:news:cnn:2020
				story_tags:
				  - some_tag

		This will kick off the following jobs:
		  Benchmark                   Configuration       Story                Story Tag
		- loading.desktop             linux-perf          AirBnB_warm
		- loading.desktop             linux-perf          ArsTechnica_warm
		- loading.desktop             Win 7 Perf          AirBnB_warm
		- loading.desktop             Win 7 Perf          ArsTechnica_warm
		- system_health.common_mobile android-pixel2-perf browse:news:cnn:2020
		- system_health.common_mobile android-pixel2-perf                      some_tag

		Comparing at different commits:
			batchexperiment-telemetry-start -base-commit <...> -exp-commit <...> \
			    --batch-config=...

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
		A .yaml describing the set of device + benchmark + story combinations to be run.
	`))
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

	// TODO: Generate BatchID
	batch_id := "424242"
	fmt.Println("Created the following job batch: ", batch_id)

	for _, config := range run_config_set.BatchExperiments {
		for _, bot_config := range config.Configs {
			for _, story := range config.Stories {
				_, err = e.ExecuteTelemetryJob(ctx, c, e.GetExperiment(),
					bot_config, config.Benchmark, "", story, []string{},
					config.ExtraArgs) // TODO: Add BatchID
				if err != nil {
					return errors.Reason("Unable to start A/B job: %v", err).Err()
				}
			}
			if len(config.StoryTags) > 0 {
				_, err = e.ExecuteTelemetryJob(ctx, c, e.GetExperiment(),
					bot_config, config.Benchmark, "", "", config.StoryTags,
					config.ExtraArgs) // TODO: Add BatchID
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
