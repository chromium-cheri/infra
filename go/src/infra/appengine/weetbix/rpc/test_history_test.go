// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpc

import (
	"context"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/clock/testclock"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/resultdb/rdbperms"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"
	"go.chromium.org/luci/server/span"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"

	"infra/appengine/weetbix/internal/testutil"
	"infra/appengine/weetbix/internal/testverdicts"
	"infra/appengine/weetbix/pbutil"
	pb "infra/appengine/weetbix/proto/v1"
)

func TestTestHistoryServer(t *testing.T) {
	t.Parallel()

	Convey("TestHistoryServer", t, func() {
		ctx := testutil.SpannerTestContext(t)
		ctx, _ = testclock.UseTime(ctx, time.Date(2022, time.January, 1, 0, 0, 0, 0, time.UTC))

		ctx = auth.WithState(ctx, &authtest.FakeState{
			Identity: "user:someone@example.com",
			IdentityPermissions: []authtest.RealmPermission{
				{
					Realm:      "project:realm",
					Permission: rdbperms.PermListTestResults,
				},
				{
					Realm:      "project:realm",
					Permission: rdbperms.PermListTestExonerations,
				},
			},
		})

		now := clock.Now(ctx)

		var1 := pbutil.Variant("key1", "val1", "key2", "val1")
		var2 := pbutil.Variant("key1", "val2", "key2", "val1")
		var3 := pbutil.Variant("key1", "val2", "key2", "val2")
		var4 := pbutil.Variant("key1", "val1", "key2", "val2")

		_, err := span.ReadWriteTransaction(ctx, func(ctx context.Context) error {
			(&testverdicts.TestVariantRealm{
				Project:     "project",
				TestID:      "test_id",
				SubRealm:    "realm",
				Variant:     var1,
				VariantHash: pbutil.VariantHash(var1),
			}).SaveUnverified(ctx)

			(&testverdicts.TestVariantRealm{
				Project:     "project",
				TestID:      "test_id",
				SubRealm:    "realm",
				Variant:     var2,
				VariantHash: pbutil.VariantHash(var2),
			}).SaveUnverified(ctx)

			(&testverdicts.TestVariantRealm{
				Project:     "project",
				TestID:      "test_id",
				SubRealm:    "realm",
				Variant:     var3,
				VariantHash: pbutil.VariantHash(var3),
			}).SaveUnverified(ctx)

			(&testverdicts.TestVariantRealm{
				Project:     "project",
				TestID:      "test_id",
				SubRealm:    "realm2",
				Variant:     var4,
				VariantHash: pbutil.VariantHash(var4),
			}).SaveUnverified(ctx)

			builder := &testverdicts.TestVerdictBuilder{}
			builder.
				WithProject("project").
				WithTestID("test_id").
				WithSubRealm("realm").
				WithExpectedCount(1)
			builder.
				WithPartitionTime(now.Add(-1 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var1)).
				WithIngestedInvocationID("inv1").
				WithHasUnsubmittedChanges(false).
				Build().
				SaveUnverified(ctx)
			builder.
				WithPartitionTime(now.Add(-1 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var1)).
				WithIngestedInvocationID("inv2").
				WithHasUnsubmittedChanges(false).
				Build().
				SaveUnverified(ctx)
			builder.
				WithPartitionTime(now.Add(-1 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var2)).
				WithIngestedInvocationID("inv1").
				WithHasUnsubmittedChanges(false).
				Build().
				SaveUnverified(ctx)
			builder.
				WithPartitionTime(now.Add(-2 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var1)).
				WithIngestedInvocationID("inv1").
				WithHasUnsubmittedChanges(false).
				Build().
				SaveUnverified(ctx)
			builder.
				WithPartitionTime(now.Add(-2 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var1)).
				WithIngestedInvocationID("inv2").
				WithHasUnsubmittedChanges(true).
				Build().
				SaveUnverified(ctx)
			builder.
				WithPartitionTime(now.Add(-2 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var2)).
				WithIngestedInvocationID("inv1").
				WithHasUnsubmittedChanges(true).
				Build().
				SaveUnverified(ctx)
			builder.
				WithPartitionTime(now.Add(-3 * time.Hour)).
				WithVariantHash(pbutil.VariantHash(var3)).
				WithIngestedInvocationID("inv1").
				WithHasUnsubmittedChanges(true).
				Build().
				SaveUnverified(ctx)

			return nil
		})
		So(err, ShouldBeNil)

		server := NewTestHistoryServer()

		Convey("Query", func() {
			req := &pb.QueryTestHistoryRequest{
				Project: "project",
				TestId:  "test_id",
				Predicate: &pb.TestVerdictPredicate{
					SubRealm: "realm",
				},
				PageSize: 5,
			}

			Convey("unauthorised requests are rejected", func() {
				testPerm := func(ctx context.Context) {
					res, err := server.Query(ctx, req)
					So(err, ShouldErrLike, `caller does not have permission`, `in realm "project:realm"`)
					So(err, ShouldHaveGRPCStatus, codes.PermissionDenied)
					So(res, ShouldBeNil)
				}

				// No permission.
				ctx = auth.WithState(ctx, &authtest.FakeState{
					Identity: "user:someone@example.com",
				})
				testPerm(ctx)

				// testResults.list only.
				ctx = auth.WithState(ctx, &authtest.FakeState{
					Identity: "user:someone@example.com",
					IdentityPermissions: []authtest.RealmPermission{
						{
							Realm:      "project:realm",
							Permission: rdbperms.PermListTestResults,
						},
						{
							Realm:      "project:other_realm",
							Permission: rdbperms.PermListTestExonerations,
						},
					},
				})
				testPerm(ctx)

				// testExonerations.list only.
				ctx = auth.WithState(ctx, &authtest.FakeState{
					Identity: "user:someone@example.com",
					IdentityPermissions: []authtest.RealmPermission{
						{
							Realm:      "project:other_realm",
							Permission: rdbperms.PermListTestResults,
						},
						{
							Realm:      "project:realm",
							Permission: rdbperms.PermListTestExonerations,
						},
					},
				})
				testPerm(ctx)
			})

			Convey("e2e", func() {
				res, err := server.Query(ctx, req)
				So(err, ShouldBeNil)
				So(res, ShouldResembleProto, &pb.QueryTestHistoryResponse{
					Verdicts: []*pb.TestVerdict{
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var1),
							InvocationId:  "inv1",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-1 * time.Hour)),
						},
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var1),
							InvocationId:  "inv2",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-1 * time.Hour)),
						},
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var2),
							InvocationId:  "inv1",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-1 * time.Hour)),
						},
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var1),
							InvocationId:  "inv1",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-2 * time.Hour)),
						},
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var1),
							InvocationId:  "inv2",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-2 * time.Hour)),
						},
					},
					NextPageToken: res.NextPageToken,
				})
				So(res.NextPageToken, ShouldNotBeEmpty)

				req.PageToken = res.NextPageToken
				res, err = server.Query(ctx, req)
				So(err, ShouldBeNil)
				So(res, ShouldResembleProto, &pb.QueryTestHistoryResponse{
					Verdicts: []*pb.TestVerdict{
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var2),
							InvocationId:  "inv1",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-2 * time.Hour)),
						},
						{
							TestId:        "test_id",
							VariantHash:   pbutil.VariantHash(var3),
							InvocationId:  "inv1",
							Status:        pb.TestVerdictStatus_EXPECTED,
							PartitionTime: timestamppb.New(now.Add(-3 * time.Hour)),
						},
					},
				})
			})
		})
	})
}

func TestValidateQueryTestHistoryRequest(t *testing.T) {
	t.Parallel()

	Convey("validateQueryTestHistoryRequest", t, func() {
		req := &pb.QueryTestHistoryRequest{
			Project: "project",
			TestId:  "test_id",
			Predicate: &pb.TestVerdictPredicate{
				SubRealm: "realm",
			},
			PageSize: 5,
		}

		Convey("valid", func() {
			err := validateQueryTestHistoryRequest(req)
			So(err, ShouldBeNil)
		})

		Convey("no project", func() {
			req.Project = ""
			err := validateQueryTestHistoryRequest(req)
			So(err, ShouldErrLike, "project missing")
		})

		Convey("no test_id", func() {
			req.TestId = ""
			err := validateQueryTestHistoryRequest(req)
			So(err, ShouldErrLike, "test_id missing")
		})

		Convey("no page size", func() {
			req.PageSize = 0
			err := validateQueryTestHistoryRequest(req)
			So(err, ShouldBeNil)
		})

		Convey("negative page size", func() {
			req.PageSize = -1
			err := validateQueryTestHistoryRequest(req)
			So(err, ShouldErrLike, "page_size", "negative")
		})
	})
}
