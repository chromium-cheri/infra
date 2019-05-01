// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package metrics stores the reported JSON metrics from depot_tools into a
// BigQuery table.
package metrics

import (
	"go.chromium.org/luci/common/tsmon/distribution"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
	"go.chromium.org/luci/server/router"
)

// chromiumSrc is the URL of the chromium/src repo. It is counted apart from all
// the other repos.
const chromiumSrc = "https://chromium.googlesource.com/chromium/src"

var (
	// GitPushCount counts the number of git push executions per repo and exit
	// code.
	GitPushCount = metric.NewCounter(
		"depot_tools_metrics/git_push_count",
		"Number of git push executions",
		&types.MetricMetadata{Units: "Pushes"},
		field.String("repo"),
		field.Int("exit_code"),
	)

	// GitPushLatency keeps track of how long it takes to run git push per repo.
	GitPushLatency = metric.NewCumulativeDistribution(
		"depot_tools_metrics/git_push_latency",
		"Time it takes to run git push.",
		&types.MetricMetadata{Units: types.Milliseconds},
		distribution.DefaultBucketer,
		field.String("repo"),
	)
)

// gitPushMetrics stores the git push metrics to be reported to ts_mon.
type gitPushMetrics struct {
	Repo     string
	ExitCode int
	Duration float64
}

// extractGitPushMetrics extracts the metrics from the JSON file to be reported
// to ts_mon. Returns the extracted git push metrics and a bool to indicate if
// the JSON report included the metrics needed to report a git push execution.
func extractGitPushMetrics(m Metrics) (gitPushMetrics, bool) {
	var gitMetrics gitPushMetrics

	projectURL := "everything_else"
	if projectURLs, ok := m["project_urls"].([]interface{}); !ok {
		return gitMetrics, false
	} else if projectURLs[0].(string) == chromiumSrc {
		projectURL = chromiumSrc
	}

	subCommands, ok := m["sub_commands"].([]interface{})
	if !ok {
		return gitMetrics, false
	}

	for _, inter := range subCommands {
		subCommand, ok := inter.(map[string]interface{})
		if !ok {
			continue
		}
		command, ok := subCommand["command"].(string)
		if !ok || command != "git push" {
			continue
		}
		executionTime, ok := subCommand["execution_time"].(float64)
		if !ok {
			continue
		}
		exitCode, ok := subCommand["exit_code"].(float64)
		if !ok {
			continue
		}
		gitMetrics.Repo = projectURL
		gitMetrics.ExitCode = int(exitCode)
		gitMetrics.Duration = executionTime
		return gitMetrics, true
	}

	return gitMetrics, false
}

// reportTsMonMetrics extracts metrics from the JSON report and reports them to
// ts_mon.
func reportTsMonMetrics(c *router.Context, m Metrics) {
	if gp, valid := extractGitPushMetrics(m); valid {
		GitPushCount.Add(c.Context, 1, gp.Repo, gp.ExitCode)
		GitPushLatency.Add(c.Context, gp.Duration, gp.Repo)
	}
}
