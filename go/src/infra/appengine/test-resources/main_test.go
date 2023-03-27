// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"infra/appengine/test-resources/api"
	"infra/appengine/test-resources/internal/testmetrics"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
)

func TestUpdateDailySummary(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()

	Convey("Valid request", t, func() {
		mock := testmetrics.NewMockIClient(ctrl)

		srv := &testResourcesServer{
			Client: mock,
		}

		Convey("Valid request", func() {
			mock.EXPECT().UpdateSummary(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, req *api.UpdateMetricsTableRequest) (*api.UpdateMetricsTableResponse, error) {
				return &api.UpdateMetricsTableResponse{}, nil
			}).Times(1)
			resp, err := srv.UpdateMetricsTable(ctx, &api.UpdateMetricsTableRequest{
				FromDate: "2023-01-01",
				ToDate:   "2023-01-02",
				Period:   api.Period_DAY,
			})

			So(err, ShouldBeNil)
			So(resp, ShouldNotBeNil)
		})
		Convey("Unsupported Period", func() {
			srv := &testResourcesServer{}

			resp, err := srv.UpdateMetricsTable(ctx, &api.UpdateMetricsTableRequest{
				FromDate: "2023-01-01",
				ToDate:   "2023-01-02",
				Period:   api.Period_UNSPECIFIED,
			})

			So(resp, ShouldBeNil)
			So(err, ShouldBeError)
		})
	})
}
