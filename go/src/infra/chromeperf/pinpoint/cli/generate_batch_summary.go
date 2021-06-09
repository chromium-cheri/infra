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
	"bufio"
	"context"
	"fmt"
	"infra/chromeperf/output"
	"infra/chromeperf/pinpoint"
	"infra/chromeperf/pinpoint/cli/render"
	"infra/chromeperf/pinpoint/proto"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
)

const gerrit_base_url = "https://chromium-review.googlesource.com/q/"

type generateBatchSummary struct {
	baseCommandRun
	presetsMixin
	batch_file, batch_id string
}

func cmdGenerateBatchSummary(p Param) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "generate-batch-summary presets-file preset {batch-id | batch-file}",
		ShortDesc: text.Doc(`
			Summarizes a set of metrics (defined in the preset) for a batch of tests.
		`),
		LongDesc: text.Doc(`
		    Generates a .csv for each benchmark in the batch.
			Each story gets one row, and each metric defined in the preset
			gets three columns (p-value, Median (A), and Median (B)).
		`),
		CommandRun: wrapCommand(p, func() pinpointCommand {
			return &generateBatchSummary{}
		}),
	}
}

func (e *generateBatchSummary) RegisterFlags(p Param) {
	uc := e.baseCommandRun.RegisterFlags(p)
	e.presetsMixin.RegisterFlags(&e.Flags, uc)
	e.Flags.StringVar(&e.batch_id, "batch-id", "", text.Doc(`
		The batch ID to analyze.
	`))
	e.Flags.StringVar(&e.batch_file, "batch-file", "", text.Doc(`
		The file containing a list of job IDs to analyze
	`))
}

type experimentResult struct {
	Report          *experimentReport
	Cfg, Story, URL string
}

func (e *generateBatchSummary) getJobs(ctx context.Context, c proto.PinpointClient) ([]*proto.Job, error) {
	var jobs []*proto.Job
	if e.batch_id != "" {
		req := &proto.ListJobsRequest{Filter: "batch_id=" + e.batch_id}
		resp, err := c.ListJobs(ctx, req)
		if err != nil {
			return jobs, err
		}
		jobs = resp.Jobs
	} else if e.batch_file != "" {
		infile, err := os.Open(e.batch_file)
		if err != nil {
			return jobs, err
		}
		defer infile.Close()

		scanner := bufio.NewScanner(infile)
		for scanner.Scan() {
			job_id := scanner.Text()
			fmt.Println("Fetching " + job_id)
			req := &proto.GetJobRequest{Name: pinpoint.LegacyJobName(job_id)}
			j, err := c.GetJob(ctx, req)
			if err != nil {
				return jobs, errors.Annotate(err, "failed during GetJob").Err()
			}
			jobs = append(jobs, j)
		}
	} else {
		return jobs, fmt.Errorf("--batch-id or --batch-file must be specified!")
	}

	if len(jobs) == 0 {
		return jobs, fmt.Errorf("No jobs were run")
	}
	return jobs, nil
}

func (e *generateBatchSummary) waitAndDownloadJobArtifacts(ctx context.Context, c proto.PinpointClient, o io.Writer, jobs []*proto.Job) error {
	w := waitForJobMixin{
		wait:  true,
		quiet: false,
	}
	dr := downloadResultsMixin{
		downloadResults: false,
	}
	da := downloadArtifactsMixin{
		downloadArtifacts: true,
		selectArtifacts:   "test",
	}
	return waitAndDownloadJobList(&e.baseCommandRun,
		w, dr, da, ctx, o, c, jobs)
}

func (e *generateBatchSummary) getChangeConfigs(j *proto.Job) (changeConfig, changeConfig, error) { // baseChangeConfig, expChangeConfig
	manifest, err := loadManifestFromJob(e.baseCommandRun.workDir, j)
	if err != nil {
		return changeConfig{}, changeConfig{}, err
	}
	return manifest.Base, manifest.Experiment, nil
}

// Searches the job for the first output.json file.
// We use this to determine the benchmark and story.
func loadOutput(config *changeConfig, rootDir string) (*output.Output, error) {
	var r *output.Output = nil
	for _, a := range config.Artifacts {
		if a.Selector != "test" {
			continue
		}
		for _, f := range a.Files {
			dir := filepath.Join(rootDir, f.Path)
			if err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
				if d.IsDir() {
					return nil
				}
				if d.Name() == "output.json" {
					jf, err := os.Open(path)
					if err != nil {
						return errors.Annotate(err, "failed loading file: %q", path).Err()
					}
					defer jf.Close()
					r, err = output.NewFromJSON(jf)
					return nil
				}
				return nil
			}); err != nil {
				return nil, err
			}
		}
	}
	if r == nil {
		return nil, fmt.Errorf("Could not find an output.json")
	}

	return r, nil
}

func (e *generateBatchSummary) getExperimentResults(jobs []*proto.Job) (map[string][]experimentResult, error) {
	resultMap := make(map[string][]experimentResult) // map[benchmark_name] -> list of experimentResult
	for _, j := range jobs {
		url, err := render.JobURL(j)
		if err != nil {
			return resultMap, err
		}
		job_id, err := render.JobID(j)
		if err != nil {
			return nil, err
		}
		manifest, err := loadManifestFromJob(e.baseCommandRun.workDir, j)
		if err != nil {
			return resultMap, err
		}
		root_dir := path.Join(e.baseCommandRun.workDir, job_id)
		report, err := analyzeExperiment(manifest, root_dir)
		if err != nil {
			return resultMap, err
		}

		// Derive benchmark, story, and pass/fail
		var benchmark, story, status string
		output, err := loadOutput(&manifest.Base, root_dir)
		if err != nil {
			fmt.Printf("Skipping job %s due to error %s", url, err)
			continue
		}
		if len(output.Tests) != 1 {
			fmt.Printf("Skipping job with number of benchmarks != 1")
			continue
		}
		for b, stories := range output.Tests {
			if len(stories) != 1 {
				break // Skip below
			}
			benchmark = string(b)
			for s, result := range stories {
				story = string(s)
				status = result.Actual
			}
		}
		if status == "" {
			fmt.Printf("Skipping job with number of stories != 1")
			continue
		}
		if status != "PASS" {
			fmt.Println("Skipping failing story " + story)
			continue
		}

		values := experimentResult{
			Report: report,
			Cfg:    manifest.Config,
			Story:  story,
			URL:    url,
		}
		resultMap[benchmark] = append(resultMap[benchmark], values)
	}
	return resultMap, nil
}

func getGerritURL(res string) string {
	if res == "" {
		return ""
	}
	return gerrit_base_url + res
}

func (e *generateBatchSummary) generateABCSV(
	results_dir string,
	base_change, exp_change changeConfig) error {
	outfile_path := path.Join(results_dir, "cover.csv")
	fmt.Println("Generating cover " + outfile_path)
	outfile, err := os.Create(outfile_path)
	if err != nil {
		return err
	}
	defer outfile.Close()

	outfile.WriteString(",A,B\n")
	outfile.WriteString(fmt.Sprintf("Commit,%s,%s\n", getGerritURL(base_change.Commit), getGerritURL(exp_change.Commit)))
	outfile.WriteString(fmt.Sprintf("Applied Change,%s,%s\n", getGerritURL(base_change.Change), getGerritURL(exp_change.Change)))

	fmt.Printf("%s\n%s\n", exp_change.Commit, exp_change.Change)
	return nil
}

func (e *generateBatchSummary) generateBenchmarkCSVs(results_dir string, p preset, experiment_results map[string][]experimentResult) error {
	for b, story_results := range experiment_results {
		_, found := (*p.BatchSummaryReportSpec)[b]
		if !found {
			fmt.Printf("Preset does not define metrics for benchmark " + b)
			continue
		}
		metrics := (*p.BatchSummaryReportSpec)[b].Metrics

		outfile_path := path.Join(results_dir, b+".csv")
		fmt.Println("Generating report " + outfile_path)
		outfile, err := os.Create(outfile_path)
		if err != nil {
			return err
		}
		defer outfile.Close()
		outfile.WriteString("URL,Cfg,Story,")
		for _, m := range *metrics {
			outfile.WriteString("," + m.Name + ",,")
		}
		outfile.WriteString("\n,,,")
		for range *metrics {
			outfile.WriteString("pval,Median (A),Median (B),")
		}
		outfile.WriteString("\n")
		for _, result := range story_results {
			outfile.WriteString(fmt.Sprintf("%s,%s,%s,", result.URL, result.Cfg, result.Story))
			for _, m := range *metrics {
				report, found := result.Report.Reports[metricNameKey(m.Name)]
				if found {
					outfile.WriteString(fmt.Sprintf("%.6f,%.5f,%.5f,", report.PValue, report.Measurements[baseLabel].Median, report.Measurements[expLabel].Median))
				} else {
					outfile.WriteString("???,???,???,")
				}
			}
			outfile.WriteString("\n")
		}
	}
	return nil
}

func (e *generateBatchSummary) analyzeArtifactsAndGenerateCSVs(output_dir string, p preset, batch_id string, jobs []*proto.Job) error {
	// Analyze all artifacts
	base_change, exp_change, err := e.getChangeConfigs(jobs[0])
	if err != nil {
		return err
	}
	experiment_results, err := e.getExperimentResults(jobs)

	// Generate CSVs
	results_dir := path.Join(output_dir, batch_id+"_summaries")
	if err := removeExisting(results_dir); err != nil {
		return errors.Annotate(err, "cannot download artifacts").Err()
	}
	err = os.Mkdir(results_dir, 0755)
	if err != nil {
		return err
	}
	err = e.generateABCSV(results_dir, base_change, exp_change)
	if err != nil {
		return err
	}
	err = e.generateBenchmarkCSVs(results_dir, p, experiment_results)
	if err != nil {
		return err
	}
	return nil
}

func (e *generateBatchSummary) Run(ctx context.Context, a subcommands.Application, args []string) error {
	c, err := e.pinpointClient(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to create a Pinpoint client").Err()
	}

	p, err := e.getPreset(ctx)
	if err != nil {
		return errors.Annotate(err, "unable to load preset").Err()
	}
	if p.BatchSummaryReportSpec == nil {
		return fmt.Errorf("Preset must be a batch_summary_report_spec")
	}

	// Determine the set of jobs in the batch and download all of their artifacts
	jobs, err := e.getJobs(ctx, c)
	batch_id := e.batch_id
	if e.batch_file != "" {
		batch_id = strings.TrimSuffix(filepath.Base(e.batch_file), filepath.Ext(e.batch_file))
	}
	err = e.waitAndDownloadJobArtifacts(ctx, c, a.GetOut(), jobs)
	if err != nil {
		return err
	}

	return e.analyzeArtifactsAndGenerateCSVs(e.baseCommandRun.workDir, p, batch_id, jobs)
}
