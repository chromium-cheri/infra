// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"encoding/json"
	"testing"

	"infra/chromeperf/pinpoint"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSimpleConversions(t *testing.T) {

	job := &pinpoint.JobSpec{
		Config: "some-config",
		Target: "some-build-target",
	}

	Convey("We support Bisections", t, func() {
		job.JobKind = &pinpoint.JobSpec_Bisection{
			Bisection: &pinpoint.Bisection{
				StartCommit: &pinpoint.GitilesCommit{
					Host:    "gitiles-host",
					Project: "gitiles-project",
					GitHash: "c0dec0de",
				},
				EndCommit: &pinpoint.GitilesCommit{
					Host:    "gitiles-host",
					Project: "gitiles-project",
					GitHash: "f00dc0de",
				}}}

		Convey("Creating a Performance mode job", func() {
			job.ComparisonMode = pinpoint.JobSpec_PERFORMANCE

			Convey("We support Telemetry", func() {
				telemetryJob :=
					&pinpoint.JobSpec{
						ComparisonMagnitude: 1000.0,
						Arguments: &pinpoint.JobSpec_TelemetryBenchmark{
							TelemetryBenchmark: &pinpoint.TelemetryBenchmark{
								Benchmark: "some-benchmark",
								StorySelection: &pinpoint.TelemetryBenchmark_Story{
									Story: "some-story"},
								Measurement:   "some-metric",
								GroupingLabel: "some-grouping-label",
								Statistic:     pinpoint.TelemetryBenchmark_NONE}}}
				telemetryJob.XXX_Merge(job)

				encoded, err := ConvertToJSON(telemetryJob)
				So(err, ShouldBeNil)

				v := make(map[string]interface{})
				json.Unmarshal(encoded, &v)

				So(v, ShouldContainKey, "configuration")
				So(v["configuration"], ShouldEqual, "some-config")
				So(v, ShouldContainKey, "benchmark")
				So(v["benchmark"], ShouldEqual, "some-benchmark")
				So(v, ShouldContainKey, "story")
				So(v["story"], ShouldEqual, "some-story")
				So(v, ShouldContainKey, "metric")
				So(v["metric"], ShouldEqual, "some-metric")
				So(v, ShouldContainKey, "grouping_label")
				So(v["grouping_label"], ShouldEqual, "some-grouping-label")
				So(v, ShouldContainKey, "comparison_mode")
				So(v["comparison_mode"], ShouldEqual, "performance")
				So(v, ShouldContainKey, "comparison_magnitude")
				So(v["comparison_magnitude"], ShouldEqual, 1000.0)

				// Check that we also get the bisection details correct.
				So(v, ShouldContainKey, "start_git_hash")
				So(v["start_git_hash"], ShouldEqual, "c0dec0de")
				So(v, ShouldContainKey, "end_git_hash")
				So(v["end_git_hash"], ShouldEqual, "f00dc0de")
			})

			Convey("We support GTest", nil)

		})

		Convey("Creating a Functional Comparison", func() {

			Convey("We support Telemetry", nil)

			Convey("We support GTest", nil)

		})

	})

	Convey("We support experiments", t, func() {

		Convey("Creating a Performance mode job", func() {

			Convey("We support Telemetry", nil)

			Convey("We support GTest", nil)

		})

		Convey("Creating a Functional mode job", func() {

			Convey("We support Telemetry", nil)

			Convey("We support GTest", nil)

		})

	})

}
