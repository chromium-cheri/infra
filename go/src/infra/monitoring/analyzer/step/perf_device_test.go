// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package step

import (
	"net/url"
	"testing"

	"infra/monitoring/messages"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPerfDeviceAnalyzer(t *testing.T) {
	makeSteps := func(steps []messages.Step) []*messages.BuildStep {
		failures := []*messages.BuildStep{}
		for _, s := range steps {
			if s.Results[0].(int) != 2 {
				continue
			}

			failures = append(failures, &messages.BuildStep{
				Master: &messages.MasterLocation{URL: url.URL{
					Scheme: "https",
					Host:   "build.chromium.org",
					Path:   "/p/fake.Master",
				}},
				Build: &messages.Build{
					BuilderName: "fake_builder",
					Steps:       steps,
				},
				Step: &s,
			})
		}

		return failures
	}

	Convey("test analyze", t, func() {
		Convey("empty", func() {
			steps := []messages.Step{
				{
					Name: "first",
					Results: []interface{}{
						2,
					},
				},
			}

			reasons, err := perfDeviceAnalyzer(nil, makeSteps(steps))

			So(err, ShouldBeNil)
			So(reasons, ShouldResemble, []messages.ReasonRaw{
				nil,
			})
		})

		Convey("perf step, no device affinity", func() {
			steps := []messages.Step{
				{
					Name: "first",
					Results: []interface{}{
						2,
					},
				},
				{
					Name: "perf step",
					Logs: [][]interface{}{
						{
							"stdio",
							"some step stuff",
						},
					},
					Results: []interface{}{
						2,
					},
				},
			}

			reasons, err := perfDeviceAnalyzer(nil, makeSteps(steps))

			So(err, ShouldBeNil)
			So(reasons, ShouldResemble, []messages.ReasonRaw{
				nil,
				nil,
			})
		})

		Convey("perf step, device affinity", func() {
			steps := []messages.Step{
				{
					Name: "first",
					Results: []interface{}{
						2,
					},
				},
				{
					Name: "perf step",
					Logs: [][]interface{}{
						{
							"device_affinity",
							"4",
						},
					},
					Results: []interface{}{
						2,
					},
				},
			}

			reasons, err := perfDeviceAnalyzer(nil, makeSteps(steps))

			So(err, ShouldBeNil)
			So(reasons, ShouldResemble, []messages.ReasonRaw{
				nil,
				&perfDeviceFailure{
					Builder: "fake_builder",
					Devices: []int{4},
				},
			})
		})

		Convey("multiple perf steps", func() {
			steps := []messages.Step{
				{
					Name: "first",
					Results: []interface{}{
						2,
					},
				},
				{
					Name: "perf step",
					Logs: [][]interface{}{
						{
							"device_affinity",
							"4",
						},
					},
					Results: []interface{}{
						2,
					},
				},
				{
					Name: "perf step 2",
					Logs: [][]interface{}{
						{
							"device_affinity",
							"4",
						},
					},
					Results: []interface{}{
						2,
					},
				},
				{
					Name: "perf step 3",
					Logs: [][]interface{}{
						{
							"device_affinity",
							"4",
						},
					},
					Results: []interface{}{
						2,
					},
				},
			}

			reasons, err := perfDeviceAnalyzer(nil, makeSteps(steps))

			So(err, ShouldBeNil)
			So(reasons, ShouldResemble, []messages.ReasonRaw{
				nil,
				&perfDeviceFailure{
					Builder: "fake_builder",
					Devices: []int{4},
				},
			})
		})

		/**
		tests := []struct {
			name       string
			failures   []*messages.BuildStep
			wantResult []messages.ReasonRaw
			wantErr    error
		}{
			{
				name:       "empty",
				wantResult: []messages.ReasonRaw{},
			},
			{
				name: "non-perf device failure",
				failures: []*messages.BuildStep{
					{
						Master: &messages.MasterLocation{URL: url.URL{
							Scheme: "https",
							Host:   "build.chromium.org",
							Path:   "/p/fake.Master",
						}},
						Build: &messages.Build{
							BuilderName: "fake_builder",
							Steps:
						},
						Step: &messages.Step{
							Name: "tests_compile",
						},
					},
				},
				wantResult: []messages.ReasonRaw{
					nil,
				},
			},
			{
				name: "test step failure",
				failures: []*messages.BuildStep{
					{
						Master: &messages.MasterLocation{URL: url.URL{
							Scheme: "https",
							Host:   "build.chromium.org",
							Path:   "/p/fake.Master",
						}},
						Build: &messages.Build{
							BuilderName: "fake_builder",
						},
						Step: &messages.Step{
							Name: "something_tests",
						},
					},
				},
				wantResult: []messages.ReasonRaw{
					&perfDeviceFailure{},
				},
			},
			{
				name: "flaky",
				failures: []*messages.BuildStep{
					{
						Master: &messages.MasterLocation{URL: url.URL{
							Scheme: "https",
							Host:   "build.chromium.org",
							Path:   "/p/fake.Master",
						}},
						Build: &messages.Build{
							BuilderName: "fake_builder",
						},
						Step: &messages.Step{
							Name: "something_tests",
						},
					},
				},
				wantResult: []messages.ReasonRaw{
					&perfDeviceFailure{},
				},
			},
		}

		for _, test := range tests {
			test := test
			Convey(test.name, func() {
				gotResult, gotErr := perfDeviceAnalyzer(nil, test.failures)
				So(gotErr, ShouldEqual, test.wantErr)
				So(gotResult, ShouldResemble, test.wantResult)
			})
		}
		*/
	})
}

func TestPerfDeviceFailure(t *testing.T) {
	t.Parallel()

	Convey("test", t, func() {
		Convey("devicesStr", func() {
			p := &perfDeviceFailure{
				Devices: []int{1},
			}
			Convey("one device", func() {
				So(p.devicesStr(), ShouldEqual, "1")
			})

			p.Devices = append(p.Devices, 2)

			Convey("multiple devices", func() {
				So(p.devicesStr(), ShouldEqual, "1, 2")
			})
		})
	})
}

func TestGetDeviceAffinity(t *testing.T) {
	t.Parallel()

	Convey("test", t, func() {
		Convey("getDeviceAffinity", func() {
			step := &messages.Step{
				Logs: [][]interface{}{
					[]interface{}{
						"stdio",
						"hi",
					},
				},
			}

			Convey("non perf step", func() {
				rec, _, err := getDeviceAffinity(step)
				So(err, ShouldBeNil)
				So(rec, ShouldBeFalse)
			})

		})
	})
}
