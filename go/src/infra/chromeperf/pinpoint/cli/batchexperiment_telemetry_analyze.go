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

// Creates a unique directory for generated .csvs
func createOutputDir(string base_dirname) string, error {
	run_num := 0
	dirname := base_dirname
	for {
		dirname = String.Format("%s_%d", base_dirname, run_num)
		_, err := os.Stat(dirname)
		if os.IsNotExist(err) {
			fmt.Println("Outputting analysis to ", dirname)
			err = os.Mkdir(dirname)
			return dirname, err
		}
		else if err != nil {
			return "", err
		}
		run_num++
	}
}

func getStatistic(ctx context.Context, c pinpoint.PinpointClient,
	experiment_url, metric string, statistic Statistic) string, error {
	return "42.0", nil
}

func analyzeStability(ctx context.Context, c pinpoint.PinpointClient,
	experiment_url string, pinpoint.RunConfig config) {
	unstable_metrics := ""
	for _, metric in config.GetMetrics()) {
		value, err := getStatistic(ctx, c, experiment_url, metric.Metric, pinpoint.TelemetryBenchmark_PAEQB)
		if value > 0.05 {
			unstable_metrics := metric.Metric + " "
		}
	}
	return unstable_metrics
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
	var jobs_proto pinpoint.BatchJobSet
	err = prototext.Unmarshal(jobsfile, &jobs_proto)
	if err != nil {
		return errors.Reason("Error unmarshaling %s: %v", e.jobs_filename, err).Err()
	}

	output_dir, err := createOutputDir(String.Replace(e.jobs_filename, ".csv", ""))
	if err != nil {
		return errors.Reason("Couldn't create output dir: %v", err).Err()
	}

	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	// Import all of the run jobs into a map
	// map[benchmark] -> BatchJob
	var jobs map[string]pinpoint.BatchJob
	for _, job := range jobs_proto.GetJobs() {
		jobs[job.Benchmark] = append(jobs[job.Benchmark], job)
	}

	// Generate a .csv for each Benchmark defined in the config.
	for _, config := range cfg_set.GetConfigs() {
		benchmark := config.Benchmark
		benchmark_jobs := jobs[benchmark]

		outfile, err := os.Create(filepath.join(output_dir, benchmark + ".csv"))
		if err != nil {
			return errors.Reason("Error creating output file for benchmark: %v", err).Err()
		}

		// Create header
		outfile.WriteString("Bot Cfg,Story,A/A,B/B,A/B,A/A Unstable?,B/B Unstable?,")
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
		outfile.WriteString('\n')

		for _, job := range benchmark_jobs {
			// Job params
			outfile.WriteString(job.BotConfig + "," + job.Story + "," + job.UrlAa + "," + job.UrlBb + "," + job.UrlAb + ",")
			// Stability
			outfile.WriteString(analyzeStability(ctx, c, job.UrlAa, config) + ",")
			outfile.WriteString(analyzeStability(ctx, c, job.UrlBb, config) + ",")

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
}
