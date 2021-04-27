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
	"infra/chromeperf/pinpoint"
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/prototext"
)

type batchExperimentTelemetryAnalyze struct {
	baseCommandRun
	config_filename, jobs_filename string
}

func cmdBatchTelemetryExperimentAnalyze(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "batchexperiment-telemetry-analyze <--config-filename> <--jobs-filename>",
		ShortDesc: "Analyzes a set of Telemetry experiments.",
		LongDesc: text.Doc(`

		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &batchExperimentTelemetryAnalyze{}
		}),
	}
}

func (e *batchExperimentTelemetryAnalyze) RegisterFlags(p Param) {
	e.baseCommandRun.RegisterFlags(p)
	e.Flags.StringVar(&e.config_filename, "config-filename", "", text.Doc(`
		The same config file used for batchexperiment-telemetry-run.
		The set of metrics and summary statistics defined for each benchmark are
		utilized to generate a report. An attempt will be made to generate a report for
		each benchmark + device config + story listed in the jobs file, so long as benchmark
		appears in this file.
	`))
	e.Flags.StringVar(&e.jobs_filename, "jobs-filename", "", text.Doc(`
		The set of Pinpoint jobs to analyze, generating the set of metrics and statistics
		specified in the config file.
	`))
}

// Creates a unique directory for generated .csvs
func createOutputDir(base_dirname string) (string, error) {
	run_num := 0
	dirname := base_dirname
	for {
		dirname = fmt.Sprintf("%s_%d", base_dirname, run_num)
		_, err := os.Stat(dirname)
		if os.IsNotExist(err) {
			fmt.Println("Outputting analysis to ", dirname)
			err = os.Mkdir(dirname, 0777)
			return dirname, err
		} else if err != nil {
			return "", err
		}
		run_num++
	}
}

func getStatistic(ctx context.Context, c pinpoint.PinpointClient,
	experiment_url, metric string, statistic pinpoint.TelemetryBenchmark_Statistic) (string, error) {
	return "42.0", nil
}

func analyzeStability(ctx context.Context, c pinpoint.PinpointClient,
	experiment_url string, config *pinpoint.RunConfig) (string, error) {
	unstable_metrics := ""
	for _, metric := range config.GetMetrics() {
		value, err := getStatistic(ctx, c, experiment_url, metric.Metric, pinpoint.TelemetryBenchmark_PAEQB)
		if err != nil {
			return unstable_metrics, err
		}
		fvalue, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return unstable_metrics, err
		}
		if fvalue > 0.05 {
			unstable_metrics += metric.Metric + " "
		}
	}
	return unstable_metrics, nil
}

func (e *batchExperimentTelemetryAnalyze) Run(ctx context.Context, a subcommands.Application, args []string) error {
	configfile, err := ioutil.ReadFile(e.config_filename)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.config_filename, err).Err()
	}
	var config_set pinpoint.RunConfigSet
	err = prototext.Unmarshal(configfile, &config_set)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.config_filename, err).Err()
	}

	jobsfile, err := ioutil.ReadFile(e.jobs_filename)
	if err != nil {
		return errors.Reason("Error reading %s: %v", e.jobs_filename, err).Err()
	}
	var jobs_proto pinpoint.BatchJobSet
	err = prototext.Unmarshal(jobsfile, &jobs_proto)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.jobs_filename, err).Err()
	}

	output_dir, err := createOutputDir(strings.Replace(e.jobs_filename, ".textproto", "", 1))
	if err != nil {
		return errors.Reason("Couldn't create output dir: %v", err).Err()
	}

	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	// Wait for all jobs to complete, and download the results
	for _, job := range jobs_proto.GetJobs() {
		_, err := WaitForJob(ctx, c, job.UrlAa, false)
		if err != nil {
			return err
		}
		_, err = WaitForJob(ctx, c, job.UrlBb, false)
		if err != nil {
			return err
		}
		_, err = WaitForJob(ctx, c, job.UrlAb, false)
		if err != nil {
			return err
		}
	}

	// Organize jobs by benchmark
	// map[benchmark] -> array[BatchJob]
	jobs := map[string][]*pinpoint.BatchJob{}
	for _, job := range jobs_proto.GetJobs() {
		jobs[job.Benchmark] = append(jobs[job.Benchmark], job)
	}

	// Generate a .csv for each Benchmark defined in the config.
	for _, config := range config_set.GetConfigs() {
		benchmark := config.Benchmark
		benchmark_jobs := jobs[benchmark]

		outfile, err := os.Create(filepath.Join(output_dir, benchmark+".csv"))
		if err != nil {
			return errors.Reason("Error creating output file for benchmark: %v", err).Err()
		}

		// Create header
		outfile.WriteString("Bot Config,Story,A/A,B/B,A/B,A/A Unstable?,B/B Unstable?,")
		// Treat significance as a special case so we can generate these in adjacent columns
		for _, metric := range config.GetMetrics() {
			outfile.WriteString(metric.Metric + " - p(A < B),")
		}
		for _, metric := range config.GetMetrics() {
			outfile.WriteString(metric.Metric + " - p(A > B),")
		}
		for _, metric := range config.GetMetrics() {
			for _, statistic := range metric.GetStatistics() {
				outfile.WriteString(metric.Metric + " - " + statistic.String() + ",")
			}
		}
		outfile.WriteString("\n")

		for _, job := range benchmark_jobs {
			// Job params and URLs
			outfile.WriteString(job.BotConfig + "," + job.Story + "," + job.UrlAa + "," + job.UrlBb + "," + job.UrlAb + ",")

			// Stability
			stability, err := analyzeStability(ctx, c, job.UrlAa, config)
			if err != nil {
				return err
			}
			outfile.WriteString(stability + ",")
			stability, err = analyzeStability(ctx, c, job.UrlBb, config)
			if err != nil {
				return err
			}
			outfile.WriteString(stability + ",")

			// p(A < B)
			for _, metric := range config.GetMetrics() {
				value, err := getStatistic(ctx, c, job.UrlAb, metric.Metric, pinpoint.TelemetryBenchmark_PALTB)
				if err != nil {
					return err
				}
				outfile.WriteString(value + ",")
			}

			// p(A > B)
			for _, metric := range config.GetMetrics() {
				value, err := getStatistic(ctx, c, job.UrlAb, metric.Metric, pinpoint.TelemetryBenchmark_PAGTB)
				if err != nil {
					return err
				}
				outfile.WriteString(value + ",")
			}

			// All other statistics
			for _, metric := range config.GetMetrics() {
				for _, statistic := range metric.GetStatistics() {
					value, err := getStatistic(ctx, c, job.UrlAb, metric.Metric, statistic)
					if err != nil {
						return err
					}
					outfile.WriteString(value + ",")
				}
			}
			outfile.WriteString("\n")
		}
	}
	return nil
}
