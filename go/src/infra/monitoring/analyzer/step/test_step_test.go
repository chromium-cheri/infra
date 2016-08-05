// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package step

import (
	"net/url"
	"testing"

	"infra/monitoring/client/test"
	"infra/monitoring/messages"

	. "github.com/smartystreets/goconvey/convey"
)

func TestTestStepFailureAlerts(t *testing.T) {
	t.Parallel()

	Convey("test TestFailureAnalyzer", t, func() {
		Convey("analyze", func() {
			tests := []struct {
				name        string
				failure     Failure
				testResults *messages.TestResults
				wantResult  messages.ReasonRaw
				wantErr     error
			}{
				{
					name:       "empty",
					wantResult: nil,
				},
				{
					name: "non-test failure",
					failure: Failure{
						Master: &messages.MasterLocation{URL: url.URL{
							Scheme: "https",
							Host:   "build.chromium.org",
							Path:   "/p/fake.Master",
						}},
						Build: messages.Build{
							BuilderName: "fake_builder",
						},
						Step: messages.Step{
							Name: "tests_compile",
						},
					},
					wantResult: nil,
				},
				{
					name: "test step failure",
					failure: Failure{
						Master: &messages.MasterLocation{URL: url.URL{
							Scheme: "https",
							Host:   "build.chromium.org",
							Path:   "/p/fake.Master",
						}},
						Build: messages.Build{
							BuilderName: "fake_builder",
						},
						Step: messages.Step{
							Name: "something_tests",
						},
					},
					testResults: &messages.TestResults{
						Tests: map[string]interface{}{
							"test_a": map[string]interface{}{
								"expected": "PASS",
								"actual":   "FAIL",
							},
						},
					},
					wantResult: &testFailure{
						TestNames: []string{"something_tests", "test_a"},
						StepName:  "something_tests",
					},
				},
				{
					name: "flaky",
					failure: Failure{
						Master: &messages.MasterLocation{URL: url.URL{
							Scheme: "https",
							Host:   "build.chromium.org",
							Path:   "/p/fake.Master",
						}},
						Build: messages.Build{
							BuilderName: "fake_builder",
						},
						Step: messages.Step{
							Name: "something_tests",
						},
					},
					testResults: &messages.TestResults{
						Tests: map[string]interface{}{
							"test_a": map[string]interface{}{
								"expected": "PASS",
								"actual":   "FAIL PASS",
							},
						},
					},
					wantResult: &testFailure{
						TestNames: []string{"something_tests"},
						StepName:  "something_tests",
					},
				},
			}

			mc := &test.MockReader{}
			a := &testFailureAnalyzer{}

			for _, test := range tests {
				test := test
				Convey(test.name, func() {
					mc.TestResultsValue = test.testResults
					gotResult, gotErr := a.analyze(mc, test.failure)
					So(gotErr, ShouldEqual, test.wantErr)
					So(gotResult, ShouldResemble, test.wantResult)
				})
			}
		})
	})
}
