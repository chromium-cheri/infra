// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testvariantupdator

import (
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"go.chromium.org/luci/server/span"
	"go.chromium.org/luci/server/tq"

	"infra/appengine/weetbix/internal/analyzedtestvariants"
	"infra/appengine/weetbix/internal/tasks/taskspb"
	"infra/appengine/weetbix/internal/testutil"
	"infra/appengine/weetbix/internal/testutil/insert"
	pb "infra/appengine/weetbix/proto/v1"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/common/clock"
	. "go.chromium.org/luci/common/testing/assertions"
)

func TestSchedule(t *testing.T) {
	Convey(`TestSchedule`, t, func() {
		ctx, skdr := tq.TestingContext(testutil.TestingContext(), nil)
		RegisterTasksClass()

		realm := "chromium:ci"
		testID := "ninja://test"
		variantHash := "deadbeef"
		task := &taskspb.UpdateTestVariant{
			TestVariantKey: &taskspb.TestVariantKey{
				Realm:       realm,
				TestId:      testID,
				VariantHash: variantHash,
			},
		}
		So(Schedule(ctx, realm, testID, variantHash), ShouldBeNil)
		So(skdr.Tasks().Payloads()[0], ShouldResembleProto, task)
	})
}

func TestUpdateTestVariantStatus(t *testing.T) {
	Convey(`updateTestVariant`, t, func() {
		ctx := testutil.SpannerTestContext(t)
		realm := "chromium:ci"
		tID := "ninja://test"
		vh := "varianthash"
		ms := []*spanner.Mutation{
			insert.AnalyzedTestVariant(realm, tID, vh, pb.AnalyzedTestVariantStatus_CONSISTENTLY_EXPECTED, nil),
			insert.Verdict(realm, tID, vh, "build-1", pb.VerdictStatus_VERDICT_FLAKY, clock.Now(ctx).UTC().Add(-2*time.Hour), nil),
		}
		testutil.MustApply(ctx, ms...)

		task := &taskspb.UpdateTestVariant{
			TestVariantKey: &taskspb.TestVariantKey{
				Realm:       realm,
				TestId:      tID,
				VariantHash: vh,
			},
		}
		sn, err := updateTestVariant(ctx, task)
		So(err, ShouldBeNil)
		So(sn, ShouldBeTrue)

		// Read the test variant to confirm the new status is really saved.
		err = analyzedtestvariants.Read(span.Single(ctx), spanner.KeySets(spanner.Key{realm, tID, vh}), func(atv *pb.AnalyzedTestVariant) error {
			So(atv.Status, ShouldEqual, pb.AnalyzedTestVariantStatus_FLAKY)
			return nil
		})
		So(err, ShouldBeNil)
	})
}
