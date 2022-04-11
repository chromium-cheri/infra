// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testverdictingester

import (
	"context"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/clock/testclock"
	. "go.chromium.org/luci/common/testing/assertions"
	rdbpbutil "go.chromium.org/luci/resultdb/pbutil"
	rdbpb "go.chromium.org/luci/resultdb/proto/v1"
	"go.chromium.org/luci/server/span"
	"go.chromium.org/luci/server/tq"
	_ "go.chromium.org/luci/server/tq/txn/spanner"

	"infra/appengine/weetbix/internal/buildbucket"
	ctrlpb "infra/appengine/weetbix/internal/ingestion/control/proto"
	"infra/appengine/weetbix/internal/resultdb"
	spanutil "infra/appengine/weetbix/internal/span"
	"infra/appengine/weetbix/internal/tasks/taskspb"
	"infra/appengine/weetbix/internal/testutil"
	"infra/appengine/weetbix/pbutil"
)

func init() {
	RegisterTaskClass()
}

func TestSchedule(t *testing.T) {
	Convey(`TestSchedule`, t, func() {
		ctx := testutil.SpannerTestContext(t)
		ctx, skdr := tq.TestingContext(ctx, nil)

		task := &taskspb.IngestTestVerdicts{
			Build:         &ctrlpb.BuildResult{},
			PartitionTime: timestamppb.New(time.Date(2025, time.January, 1, 12, 0, 0, 0, time.UTC)),
		}
		expected := proto.Clone(task).(*taskspb.IngestTestVerdicts)

		_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
			Schedule(ctx, task)
			return nil
		})
		So(err, ShouldBeNil)
		So(skdr.Tasks().Payloads()[0], ShouldResembleProto, expected)
	})
}

func TestIngestTestVerdicts(t *testing.T) {
	Convey(`TestIngestTestVerdicts`, t, func() {
		ctx := testutil.SpannerTestContext(t)
		ctx = clock.Set(ctx, testclock.New(testclock.TestRecentTimeUTC))

		Convey(`partition time`, func() {
			payload := &taskspb.IngestTestVerdicts{
				Build: &ctrlpb.BuildResult{
					Host: "host",
					Id:   13131313,
				},
				PartitionTime: timestamppb.New(clock.Now(ctx).Add(-1 * time.Hour)),
			}
			Convey(`too early`, func() {
				payload.PartitionTime = timestamppb.New(clock.Now(ctx).Add(25 * time.Hour))
				err := ingestTestVerdicts(ctx, payload)
				So(err, ShouldErrLike, "too far in the future")
			})
			Convey(`too late`, func() {
				payload.PartitionTime = timestamppb.New(clock.Now(ctx).Add(-91 * 24 * time.Hour))
				err := ingestTestVerdicts(ctx, payload)
				So(err, ShouldErrLike, "too long ago")
			})
		})

		Convey(`valid payload`, func() {
			ctl := gomock.NewController(t)
			defer ctl.Finish()

			mrc := resultdb.NewMockedClient(ctx, ctl)
			mbc := buildbucket.NewMockedClient(mrc.Ctx, ctl)
			ctx = mbc.Ctx

			bID := int64(87654321)
			inv := "invocations/build-87654321"
			realm := "chromium:ci"

			request := &bbpb.GetBuildRequest{
				Id: bID,
				Mask: &bbpb.BuildMask{
					Fields: &field_mask.FieldMask{
						Paths: []string{"input.gerrit_changes", "infra.resultdb", "status"},
					},
				},
			}
			mbc.GetBuild(request, mockedGetBuildRsp(inv))

			invReq := &rdbpb.GetInvocationRequest{
				Name: inv,
			}
			invRes := &rdbpb.Invocation{
				Name:  inv,
				Realm: realm,
			}
			mrc.GetInvocation(invReq, invRes)

			tvReq := &rdbpb.QueryTestVariantsRequest{
				Invocations: []string{inv},
				PageSize:    1000,
			}
			mrc.QueryTestVariants(tvReq, mockedQueryTestVariantsRsp())

			payload := &taskspb.IngestTestVerdicts{
				Build: &ctrlpb.BuildResult{
					Host: "cr-buildbucket-dev.appspot.com",
					Id:   bID,
				},
				PartitionTime: timestamppb.New(clock.Now(ctx)),
			}
			err := ingestTestVerdicts(ctx, payload)
			So(err, ShouldBeNil)

			// Validate IngestedInvocations table is populated.
			var b spanutil.Buffer
			fields := []string{"Project", "IngestedInvocationId", "SubRealm", "PartitionTime", "HasUnsubmittedChanges", "HasContributedToClSubmission"}
			err = span.Read(span.Single(ctx), "IngestedInvocations", spanner.AllKeys(), fields).Do(
				func(row *spanner.Row) error {
					var proj string
					var ingestedInvocationId string
					var subRealm string
					var partitionTime *timestamppb.Timestamp
					var hasUnsubmittedChanges bool
					var hasContributedToClSubmission bool
					err = b.FromSpanner(row, &proj, &ingestedInvocationId, &subRealm, &partitionTime, &hasUnsubmittedChanges, &hasContributedToClSubmission)
					So(err, ShouldBeNil)

					So(proj, ShouldEqual, "chromium")
					So(ingestedInvocationId, ShouldEqual, "build-87654321")
					So(subRealm, ShouldEqual, "ci")
					So(partitionTime, ShouldResembleProto, payload.PartitionTime)
					So(hasUnsubmittedChanges, ShouldBeFalse)
					So(hasContributedToClSubmission, ShouldBeFalse)

					return nil
				},
			)

			// Validate TestVerdicts table is populated.
			fields = []string{
				"Project", "TestId", "PartitionTime", "VariantHash", "IngestedInvocationId", "SubRealm", "ExpectedCount",
				"UnexpectedCount", "SkippedCount", "IsExonerated", "PassedAvgDurationUsec", "HasUnsubmittedChanges",
				"HasContributedToClSubmission",
			}
			tvs := make([]*testVerdictEntry, 0)
			err = span.Read(span.Single(ctx), "TestVerdicts", spanner.AllKeys(), fields).Do(
				func(row *spanner.Row) error {
					tv := &testVerdictEntry{}
					err = b.FromSpanner(
						row,
						&tv.Project,
						&tv.TestID,
						&tv.PartitionTime,
						&tv.VariantHash,
						&tv.IngestedInvocationId,
						&tv.SubRealm,
						&tv.ExpectedCount,
						&tv.UnexpectedCount,
						&tv.SkippedCount,
						&tv.IsExonerated,
						&tv.PassedAvgDurationUsec,
						&tv.HasUnsubmittedChanges,
						&tv.HasContributedToClSubmission,
					)
					So(err, ShouldBeNil)
					tvs = append(tvs, tv)

					return nil
				},
			)
			So(tvs, ShouldResemble, []*testVerdictEntry{
				{
					Project:                      "chromium",
					TestID:                       "test_id_1",
					PartitionTime:                payload.PartitionTime.AsTime(),
					VariantHash:                  "hash_1",
					IngestedInvocationId:         "build-87654321",
					SubRealm:                     "ci",
					ExpectedCount:                0,
					UnexpectedCount:              1,
					SkippedCount:                 0,
					IsExonerated:                 false,
					PassedAvgDurationUsec:        0,
					HasUnsubmittedChanges:        false,
					HasContributedToClSubmission: false,
				},
				{
					Project:                      "chromium",
					TestID:                       "test_id_1",
					PartitionTime:                payload.PartitionTime.AsTime(),
					VariantHash:                  "hash_2",
					IngestedInvocationId:         "build-87654321",
					SubRealm:                     "ci",
					ExpectedCount:                1,
					UnexpectedCount:              1,
					SkippedCount:                 0,
					IsExonerated:                 false,
					PassedAvgDurationUsec:        1000000,
					HasUnsubmittedChanges:        false,
					HasContributedToClSubmission: false,
				},
				{
					Project:                      "chromium",
					TestID:                       "test_id_2",
					PartitionTime:                payload.PartitionTime.AsTime(),
					VariantHash:                  "hash_1",
					IngestedInvocationId:         "build-87654321",
					SubRealm:                     "ci",
					ExpectedCount:                2,
					UnexpectedCount:              1,
					SkippedCount:                 0,
					IsExonerated:                 false,
					PassedAvgDurationUsec:        2000000,
					HasUnsubmittedChanges:        false,
					HasContributedToClSubmission: false,
				},
				{
					Project:                      "chromium",
					TestID:                       "test_id_2",
					PartitionTime:                payload.PartitionTime.AsTime(),
					VariantHash:                  "hash_2",
					IngestedInvocationId:         "build-87654321",
					SubRealm:                     "ci",
					ExpectedCount:                2,
					UnexpectedCount:              1,
					SkippedCount:                 0,
					IsExonerated:                 true,
					PassedAvgDurationUsec:        1000000,
					HasUnsubmittedChanges:        false,
					HasContributedToClSubmission: false,
				},
			})

			// Validate TestVariantRealms table is populated.
			fields = []string{
				"Project", "TestId", "VariantHash", "SubRealm", "Variant", "LastIngestionTime",
			}
			tvrs := make([]*testVariantRealmEntry, 0)
			err = span.Read(span.Single(ctx), "TestVariantRealms", spanner.AllKeys(), fields).Do(
				func(row *spanner.Row) error {
					tvr := &testVariantRealmEntry{}
					err = b.FromSpanner(
						row,
						&tvr.Project,
						&tvr.TestID,
						&tvr.VariantHash,
						&tvr.SubRealm,
						&tvr.Variant,
						&tvr.LastIngestionTime,
					)
					So(err, ShouldBeNil)
					tvrs = append(tvrs, tvr)

					return nil
				},
			)
			So(tvrs, ShouldResemble, []*testVariantRealmEntry{
				{
					Project:           "chromium",
					TestID:            "test_id_1",
					VariantHash:       "hash_1",
					SubRealm:          "ci",
					Variant:           pbutil.VariantFromResultDB(rdbpbutil.Variant("k1", "v1")),
					LastIngestionTime: clock.Now(ctx),
				},
				{
					Project:           "chromium",
					TestID:            "test_id_1",
					VariantHash:       "hash_2",
					SubRealm:          "ci",
					Variant:           pbutil.VariantFromResultDB(rdbpbutil.Variant("k1", "v2")),
					LastIngestionTime: clock.Now(ctx),
				},
				{
					Project:           "chromium",
					TestID:            "test_id_2",
					VariantHash:       "hash_1",
					SubRealm:          "ci",
					Variant:           pbutil.VariantFromResultDB(rdbpbutil.Variant("k1", "v1")),
					LastIngestionTime: clock.Now(ctx),
				},
				{
					Project:           "chromium",
					TestID:            "test_id_2",
					VariantHash:       "hash_2",
					SubRealm:          "ci",
					Variant:           pbutil.VariantFromResultDB(rdbpbutil.Variant("k1", "v2")),
					LastIngestionTime: clock.Now(ctx),
				},
			})
		})
	})
}
