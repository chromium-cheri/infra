// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resultdb

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"google.golang.org/grpc"

	"go.chromium.org/luci/common/proto"
	rdbpb "go.chromium.org/luci/resultdb/proto/v1"

	. "github.com/smartystreets/goconvey/convey"
)

func TestQueryTestVariants(t *testing.T) {
	t.Parallel()

	Convey("queryTestVariants", t, func() {

		ctl := gomock.NewController(t)
		defer ctl.Finish()
		mockClient := rdbpb.NewMockResultDBClient(ctl)
		ctx := context.WithValue(context.Background(), &mockResultDBClientKey, mockClient)

		inv := "invocations/build-87654321"
		req := &rdbpb.QueryTestVariantsRequest{
			Invocations: []string{inv},
			PageSize:    1000,
		}

		resF := func(ctx context.Context, in *rdbpb.QueryTestVariantsRequest, opt grpc.CallOption) (*rdbpb.QueryTestVariantsResponse, error) {
			return &rdbpb.QueryTestVariantsResponse{
				TestVariants:  []*rdbpb.TestVariant{},
				NextPageToken: expectedTestVariantsPageToken,
			}, nil
		}
		mockClient.EXPECT().QueryTestVariants(gomock.Any(), proto.MatcherEqual(req),
			gomock.Any()).DoAndReturn(resF)

		rc, err := NewClient(ctx, "rdbhost")
		So(err, ShouldBeNil)
		tvs, err := rc.queryTestVariants(ctx, inv)
		So(err, ShouldBeNil)
		So(len(tvs), ShouldEqual, 0)
	})
}
