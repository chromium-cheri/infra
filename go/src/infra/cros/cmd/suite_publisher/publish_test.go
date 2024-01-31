// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/cros/cmd/suite_publisher/internal/bqsuites"
	"infra/cros/cmd/suite_publisher/internal/suite"
	"infra/cros/cmd/suite_publisher/test"
)

func TestClosures(t *testing.T) {
	buildInfo := bqsuites.BuildInfo{
		BuildTarget:   "test",
		CrosMilestone: "111",
		CrosVersion:   "12345.6.7",
	}
	for _, tc := range []struct {
		suites map[string]suite.CentralizedSuite
		id     string
		want   []*bqsuites.SuiteClosure
	}{
		{
			suites: map[string]suite.CentralizedSuite{
				"example_suite": suite.NewSuite(test.ExampleSuite()),
			},
			id: "example_suite",
			want: []*bqsuites.SuiteClosure{
				{
					ID:    "example_suite",
					Child: "example_suite",
					Depth: 0,
					Build: buildInfo,
				},
			},
		},
		{
			suites: map[string]suite.CentralizedSuite{
				"example_suite":       suite.NewSuite(test.ExampleSuite()),
				"example_suite_set":   suite.NewSuiteSet(test.ExampleSuiteSet()),
				"example_suite_set_b": suite.NewSuiteSet(test.ExampleSuiteSetB()),
			},
			id: "example_suite_set",
			want: []*bqsuites.SuiteClosure{
				{
					ID:    "example_suite_set",
					Child: "example_suite_set",
					Depth: 0,
					Build: buildInfo,
				},
				{
					ID:    "example_suite_set",
					Child: "example_suite",
					Depth: 1,
					Build: buildInfo,
				},
				{
					ID:    "example_suite_set",
					Child: "example_suite_set_b",
					Depth: 1,
					Build: buildInfo,
				},
				{
					ID:    "example_suite_set",
					Child: "example_suite",
					Depth: 2,
					Build: buildInfo,
				},
			},
		},
	} {
		got := closures(tc.suites, tc.id, buildInfo)
		if diff := cmp.Diff(got, tc.want); diff != "" {
			t.Errorf("closures mismatch (-got +want):\n%s", diff)
		}
	}
}
