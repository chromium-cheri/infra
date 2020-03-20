package main

import (
	"encoding/json"
	"fmt"

	"infra/chromeperf/pinpoint"
)

// ConvertToJSON converts a pinpoint.JobSpec proto message into JSON that the legacy Pinpoint API supports.
func ConvertToJSON(job *pinpoint.JobSpec) ([]byte, error) {
	a := make(map[string]interface{})

	// Lift the configuration into a key.
	a["configuration"] = job.Config

	// Transcode the mode to the ones Pinpoint currently supports.
	switch job.GetComparisonMode() {
	case pinpoint.JobSpec_COMPARISON_MODE_UNSPECIFIED:
		fallthrough
	case pinpoint.JobSpec_PERFORMANCE:
		a["comparison_mode"] = "performance"
	default:
		a["comparison_mode"] = "functional"
	}

	// Turn a comparison_magnitude double and preserve accordingly.
	if job.ComparisonMagnitude != 0.0 {
		a["comparison_magnitude"] = job.ComparisonMagnitude
	}

	// Handle the spec for git hashes.
	switch jk := job.JobKind.(type) {
	case *pinpoint.JobSpec_Bisection:
		// We ignore the repository here, because legacy Pinpoint's API didn't support those.
		a["start_git_hash"] = jk.Bisection.StartCommit.GitHash
		a["end_git_hash"] = jk.Bisection.EndCommit.GitHash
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
	case nil:
		return nil, fmt.Errorf("missing required 'arguments' oneof field in JobSpec")
	}

	return json.Marshal(a)
}
