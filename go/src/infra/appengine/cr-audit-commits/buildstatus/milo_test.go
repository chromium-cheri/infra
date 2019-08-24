// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildstatus

import (
	"testing"

	"golang.org/x/net/context"
	"google.golang.org/grpc"

	"go.chromium.org/luci/common/proto/milo"
	milo_service "go.chromium.org/luci/milo/api/proto"

	. "github.com/smartystreets/goconvey/convey"
)

type MockBuildInfoClient struct {
	milo_service.BuildInfoClient
	FakeData milo_service.BuildInfoResponse
}

func (mbc *MockBuildInfoClient) Get(ctx context.Context, req *milo_service.BuildInfoRequest, opts ...grpc.CallOption) (*milo_service.BuildInfoResponse, error) {
	return &mbc.FakeData, nil
}

func TestGetBuildInfo(t *testing.T) {
	Convey("Basic", t, func() {
		mbc := &MockBuildInfoClient{
			FakeData: milo_service.BuildInfoResponse{
				Step: &milo.Step{
					Name: "FakeStep",
				},
			},
		}
		amc := &AuditMiloClient{
			BuildInfoClient: mbc,
		}
		ctx := context.Background()
		Convey("Bad build url", func() {
			b, err := amc.GetBuildInfo(ctx, "https://tempuri.com")
			So(err, ShouldNotBeNil)
			So(b, ShouldBeNil)
		})
		Convey("Good build url", func() {
			b, err := amc.GetBuildInfo(ctx, "https://tempuri.com/buildbot/m/b/1")
			So(err, ShouldBeNil)
			So(b, ShouldNotBeNil)
			So(b.Step.Name, ShouldEqual, "FakeStep")
		})
	})
}
