// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package analysis

import (
	"io/ioutil"
	"testing"
	"time"

	"github.com/luci/luci-go/common/api/buildbucket/buildbucket/v1"

	"infra/appengine/luci-migration/bbutil"
	"infra/appengine/luci-migration/storage"

	. "github.com/smartystreets/goconvey/convey"
)

const success = bbutil.ResultSuccess
const failure = bbutil.ResultFailure

func side(duration time.Duration, results ...string) groupSide {
	s := make([]*buildbucket.ApiBuildMessage, len(results))
	for i, r := range results {
		s[i] = build("dummy", duration, r)
	}
	return s
}

func TestCompare(t *testing.T) {
	t.Parallel()

	Convey("compare", t, func() {
		compareAndRender := func(groups ...*group) *comparison {
			comp := compare(groups)
			// assert renders
			So(tmplDetails.Execute(ioutil.Discard, comp), ShouldBeNil)
			return comp
		}

		//Convey("no LUCI builds", func() {
		//	comp := compareAndRender(
		//		&group{
		//			BuildSet: "set1",
		//			Buildbot: side(time.Hour, success),
		//		}
		//	)
		//	buildbot := &comparisonSide{
		//		BuildCount: 7,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: },
		//			"set2": {success: false, side: side(time.Hour, failure, failure, failure)},
		//			"set3": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//	luci := &comparisonSide{}
		//	comp := compareAndRender(buildbot, luci, 0)
		//	So(comp.Status, ShouldEqual, storage.StatusInsufficientData)
		//	So(comp.StatusReason, ShouldEqual, "LUCI builds not found")
		//})

		//Convey("insufficient LUCI build sets", func() {
		//	buildbot := &comparisonSide{
		//		BuildCount: 7,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: side(time.Hour, success)},
		//			"set2": {success: false, side: side(time.Hour, failure, failure, failure)},
		//			"set3": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//	luci := &comparisonSide{
		//		BuildCount: 1,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//
		//	comp := compareAndRender(buildbot, luci, 2)
		//	So(comp.Status, ShouldEqual, storage.StatusInsufficientData)
		//	So(comp.StatusReason, ShouldEqual, "Insufficient LUCI build sets: 1")
		//})

		//Convey("no Buildbot builds", func() {
		//	buildbot := &comparisonSide{}
		//	luci := &comparisonSide{
		//		BuildCount: 7,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: side(time.Hour, success)},
		//			"set2": {success: false, side: side(time.Hour, failure, failure, failure)},
		//			"set3": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//	comp := compareAndRender(buildbot, luci, 0)
		//	So(comp.Status, ShouldEqual, storage.StatusInsufficientData)
		//	So(comp.StatusReason, ShouldEqual, "Buildbot builds not found")
		//})
		//
		//Convey("insufficient Buildbot build sets", func() {
		//	buildbot := &comparisonSide{
		//		BuildCount: 1,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//	luci := &comparisonSide{
		//		BuildCount: 7,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: side(time.Hour, success)},
		//			"set2": {success: false, side: side(time.Hour, failure, failure, failure)},
		//			"set3": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//
		//	comp := compareAndRender(buildbot, luci, 2)
		//	So(comp.Status, ShouldEqual, storage.StatusInsufficientData)
		//	So(comp.StatusReason, ShouldEqual, "Insufficient Buildbot build sets: 1")
		//})
		//
		//Convey("insufficient common build sets", func() {
		//	buildbot := &comparisonSide{
		//		BuildCount: 2,
		//		buildSets: map[string]*buildSlice{
		//			"set1": {success: true, side: side(time.Hour, success)},
		//			"set2": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//	luci := &comparisonSide{
		//		BuildCount: 1,
		//		buildSets: map[string]*buildSlice{
		//			"set2": {success: true, side: side(time.Hour, success)},
		//			"set3": {success: true, side: side(time.Hour, success)},
		//		},
		//	}
		//
		//	comp := compareAndRender(buildbot, luci, 2)
		//	So(comp.Status, ShouldEqual, storage.StatusInsufficientData)
		//	So(comp.StatusReason, ShouldEqual, "Insufficient LUCI and Buildbot builds that share same patchsets: 1")
		//})

		Convey("LUCI is incorrect", func() {
			comp := compareAndRender(
				&group{
					SetName:  "set1",
					Buildbot: side(time.Hour, failure, success),
					LUCI:     side(time.Hour, failure, failure, failure),
				},
				&group{
					SetName:  "set2",
					Buildbot: side(time.Hour, failure, failure, failure),
					LUCI:     side(time.Hour, success, success),
				},
				&group{
					SetName:  "set3",
					Buildbot: side(time.Hour, success),
					LUCI:     side(time.Hour, success),
				},
				&group{
					SetName:  "set4",
					Buildbot: side(time.Hour, failure, failure, failure),
					LUCI:     side(time.Hour, failure, failure, failure),
				},
			)
			So(comp.Status, ShouldEqual, storage.StatusLUCINotWAI)
			So(comp.StatusReason, ShouldEqual, "Incorrect")
			So(comp.Correctness, ShouldAlmostEqual, 0.5)
			So(comp.TotalGroups, ShouldEqual, 4)
			So(comp.FalseFailures, ShouldHaveLength, 1)
			So(comp.FalseFailures[0].SetName, ShouldEqual, "set1")
			So(comp.FalseSuccesses, ShouldHaveLength, 1)
			So(comp.FalseSuccesses[0].SetName, ShouldEqual, "set2")
		})

		Convey("LUCI is correct", func() {
			comp := compareAndRender(
				&group{
					SetName:  "set1",
					Buildbot: side(time.Hour, failure, success),
					LUCI:     side(time.Hour, failure, success),
				},
				&group{
					SetName:  "set2",
					Buildbot: side(time.Hour, failure, failure, failure),
					LUCI:     side(time.Hour, failure, failure, failure),
				},
			)
			So(comp.Status, ShouldEqual, storage.StatusLUCIWAI)
			So(comp.Correctness, ShouldAlmostEqual, 1)
		})

		Convey("LUCI is fast", func() {
			comp := compareAndRender(
				&group{
					SetName:  "set1",
					Buildbot: side(100*time.Minute, success),
					LUCI:     side(90*time.Minute, success),
				},
				&group{
					SetName:  "set2",
					Buildbot: side(100*time.Minute, success),
					LUCI:     side(90*time.Minute, success),
				},
			)
			So(comp.Status, ShouldEqual, storage.StatusLUCIWAI)
			So(comp.StatusReason, ShouldEqual, "Correct and fast enough")
			So(comp.AvgTimeDelta, ShouldAlmostEqual, -10*time.Minute) // 10 min faster
			So(comp.Speed, ShouldAlmostEqual, (1.0/90.0)/(1.0/100.0))
		})

		Convey("LUCI is slow", func() {
			comp := compareAndRender(
				&group{
					SetName:  "set1",
					Buildbot: side(100*time.Minute, success),
					LUCI:     side(110*time.Minute, success),
				},
				&group{
					SetName:  "set2",
					Buildbot: side(100*time.Minute, success),
					LUCI:     side(110*time.Minute, success),
				},
			)
			So(comp.Status, ShouldEqual, storage.StatusLUCINotWAI)
			So(comp.AvgTimeDelta, ShouldAlmostEqual, 10*time.Minute)
			So(comp.Speed, ShouldAlmostEqual, (1.0/110.0)/(1.0/100.0))
		})
	})
}
