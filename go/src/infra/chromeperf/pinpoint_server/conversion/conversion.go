package conversion

import (
	"fmt"

	"infra/chromeperf/pinpoint"
)

func convertGerritChangeToURL(p *pinpoint.GerritChange) string {
	if p.Patchset == 0 {
		return fmt.Sprintf("https://%s/c/%s/+/%d", p.Host, p.Project, p.Change)
	}
	return fmt.Sprintf("https://%s/c/%s/+/%d/%d", p.Host, p.Project, p.Change, p.Patchset)
}

// ConvertToMap turns a pinpoint.JobSpec into a map which can then be HTTP form-encoded for the legacy Pinpoint API.
func ConvertToMap(job *pinpoint.JobSpec, user string) (map[string]interface{}, error) {
	a := make(map[string]interface{})
	a["user"] = user

	// Lift the configuration into a key.
	a["configuration"] = job.Config

	// Turn a comparison_magnitude double and preserve accordingly.
	if job.ComparisonMagnitude != 0.0 {
		a["comparison_magnitude"] = job.ComparisonMagnitude
	}

	// Handle the spec for git hashes.
	switch jk := job.JobKind.(type) {
	case *pinpoint.JobSpec_Bisection:
		// Transcode the mode to the ones Pinpoint currently supports.
		switch job.GetComparisonMode() {
		case pinpoint.JobSpec_COMPARISON_MODE_UNSPECIFIED:
			fallthrough
		case pinpoint.JobSpec_PERFORMANCE:
			// The legacy API uses "performance" for performance bisections, and "try" for experiments
			a["comparison_mode"] = "performance"
		default:
			a["comparison_mode"] = "functional"
		}

		// We ignore the repository here, because legacy Pinpoint's API didn't support those.
		a["start_git_hash"] = jk.Bisection.StartCommit.GitHash
		a["end_git_hash"] = jk.Bisection.EndCommit.GitHash

		if jk.Bisection.Patch != nil {
			p := jk.Bisection.Patch
			a["patch"] = convertGerritChangeToURL(p)
		}
	case *pinpoint.JobSpec_Experiment:
		// Transcode the mode to the ones Pinpoint currently supports.
		switch job.GetComparisonMode() {
		case pinpoint.JobSpec_COMPARISON_MODE_UNSPECIFIED:
			fallthrough
		case pinpoint.JobSpec_PERFORMANCE:
			// The legacy API uses "performance" for performance bisections, and "try" for experiments
			a["comparison_mode"] = "try"
		case pinpoint.JobSpec_FUNCTIONAL:
			return nil, fmt.Errorf("functional experiments not supported by legacy API")
		}

		// The legacy Pinpoint API doesn't support specifying the Gitiles host/project as it assumes the only
		// the Chromium codebase is being worked on.
		a["base_git_hash"] = jk.Experiment.BaseCommit.GitHash
		a["patch"] = convertGerritChangeToURL(jk.Experiment.ExperimentPatch)

		// Even if these are ignored, we add them anyway.
		if jk.Experiment.ExperimentCommit != nil {
			a["experiment_git_hash"] = jk.Experiment.ExperimentCommit.GitHash
		}
		if jk.Experiment.BasePatch != nil {
			a["base_patch"] = convertGerritChangeToURL(jk.Experiment.BasePatch)
		}
	}

	// Process the benchmark arguments.
	switch args := job.Arguments.(type) {
	case *pinpoint.JobSpec_TelemetryBenchmark:
		a["benchmark"] = args.TelemetryBenchmark.Benchmark
		a["metric"] = args.TelemetryBenchmark.Measurement
		a["grouping_label"] = args.TelemetryBenchmark.GroupingLabel
		switch s := args.TelemetryBenchmark.StorySelection.(type) {
		case *pinpoint.TelemetryBenchmark_Story:
			a["story"] = s.Story
		case nil:
			return nil, fmt.Errorf("missing required 'story_selection' oneof field in TelemetryBenchmark")
		}
	case *pinpoint.JobSpec_GtestBenchmark:
		a["benchmark"] = args.GtestBenchmark.Benchmark
		a["trace"] = args.GtestBenchmark.Test
		a["chart"] = args.GtestBenchmark.Measurement
	case nil:
		return nil, fmt.Errorf("missing required 'arguments' oneof field in JobSpec")
	}
	return a, nil
}
