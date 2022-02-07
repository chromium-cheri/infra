// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bugs

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"google.golang.org/protobuf/proto"

	configpb "infra/appengine/weetbix/internal/config/proto"
)

func TestThresholding(t *testing.T) {
	t.Parallel()

	Convey("With Cluster", t, func() {
		cl := &ClusterImpact{
			TestResultsFailed: MetricImpact{
				OneDay:   100,
				ThreeDay: 300,
				SevenDay: 700,
			},
			TestRunsFailed: MetricImpact{
				OneDay:   30,
				ThreeDay: 90,
				SevenDay: 210,
			},
			PresubmitRunsFailed: MetricImpact{
				OneDay:   3,
				ThreeDay: 9,
				SevenDay: 21,
			},
		}
		t := &configpb.ImpactThreshold{}
		Convey("No cluster meets empty threshold", func() {
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("test results failed thresholding", func() {
			t.TestResultsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(100)}
			So(cl.MeetsThreshold(t), ShouldBeTrue)

			t.TestResultsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(101)}
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("test runs failed thresholding", func() {
			t.TestRunsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(30)}
			So(cl.MeetsThreshold(t), ShouldBeTrue)

			t.TestRunsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(31)}
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("presubmit runs failed thresholding", func() {
			t.PresubmitRunsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(3)}
			So(cl.MeetsThreshold(t), ShouldBeTrue)

			t.PresubmitRunsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(4)}
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("one day threshold", func() {
			t.TestResultsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(100)}
			So(cl.MeetsThreshold(t), ShouldBeTrue)

			t.TestResultsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(101)}
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("three day threshold", func() {
			t.TestResultsFailed = &configpb.MetricThreshold{ThreeDay: proto.Int64(300)}
			So(cl.MeetsThreshold(t), ShouldBeTrue)

			t.TestResultsFailed = &configpb.MetricThreshold{ThreeDay: proto.Int64(301)}
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("seven day threshold", func() {
			t.TestResultsFailed = &configpb.MetricThreshold{SevenDay: proto.Int64(700)}
			So(cl.MeetsThreshold(t), ShouldBeTrue)

			t.TestResultsFailed = &configpb.MetricThreshold{SevenDay: proto.Int64(701)}
			So(cl.MeetsThreshold(t), ShouldBeFalse)
		})
		Convey("Threshold with deflation", func() {
			// With 15% hysteresis, leads to effective threshold of
			// 100 / 1.15 = 86.
			t.TestResultsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(100)}
			cl.TestResultsFailed.OneDay = 86
			So(cl.MeetsThreshold(InflateThreshold(t, -15)), ShouldBeTrue)
			cl.TestResultsFailed.OneDay = 85
			So(cl.MeetsThreshold(InflateThreshold(t, -15)), ShouldBeFalse)
		})
		Convey("Threshold with inflation", func() {
			// With 15% hysteresis, leads to effective threshold of
			// 100 * 1.15 = 115.
			t.TestResultsFailed = &configpb.MetricThreshold{OneDay: proto.Int64(100)}
			cl.TestResultsFailed.OneDay = 115
			So(cl.MeetsThreshold(InflateThreshold(t, 15)), ShouldBeTrue)
			cl.TestResultsFailed.OneDay = 114
			So(cl.MeetsThreshold(InflateThreshold(t, 15)), ShouldBeFalse)
		})
	})
}
