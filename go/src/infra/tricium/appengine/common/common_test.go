// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"testing"

	"golang.org/x/net/context"

	"github.com/luci/gae/impl/memory"
	"github.com/luci/luci-go/common/logging/memlogger"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/auth/authtest"
	"github.com/luci/luci-go/server/auth/identity"
	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
)

const (
	project    = "playground/gerrit-tricium"
	okACLGroup = "tricium-playground-requesters"
	okACLUser  = "user:ok@example.com"
)

// mockConfigProvider mocks the common.ConfigProvider interface.
type mockConfigProvider struct {
}

func (*mockConfigProvider) LoadServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	return &tricium.ServiceConfig{
		Projects: []*tricium.ProjectDetails{
			{
				Name: project,
			},
		},
	}, nil
}

func (*mockConfigProvider) LoadProjectConfig(c context.Context, p string) (*tricium.ProjectConfig, error) {
	return &tricium.ProjectConfig{
		Name: project,
		Acls: []*tricium.Acl{
			{
				Role:  tricium.Acl_REQUESTER,
				Group: okACLGroup,
			},
			{
				Role:     tricium.Acl_REQUESTER,
				Identity: okACLUser,
			},
		},
	}, nil
}

func TestLaunchRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := memory.Use(memlogger.Use(context.Background()))

		Convey("Known project is known", func() {
			ok, err := ProjectIsKnown(ctx, project, &mockConfigProvider{})
			So(err, ShouldBeNil)
			So(ok, ShouldBeTrue)
		})

		Convey("Unknown project is unknown", func() {
			ok, err := ProjectIsKnown(ctx, "blabla", &mockConfigProvider{})
			So(err, ShouldBeNil)
			So(ok, ShouldBeFalse)
		})

		Convey("Anyone can read (TODO: change later)", func() {
			ps, err := CanRead(ctx, &mockConfigProvider{})
			So(err, ShouldBeNil)
			So(len(ps), ShouldEqual, 1)
			So(ps[0], ShouldEqual, "all")
		})

		Convey("Only users in OK ACL group can request", func() {
			ctx = auth.WithState(ctx, &authtest.FakeState{
				Identity:       "user:abc@example.com",
				IdentityGroups: []string{okACLGroup},
			})
			ok, err := CanRequest(ctx, project, &mockConfigProvider{})
			So(err, ShouldBeNil)
			So(ok, ShouldBeTrue)
		})

		Convey("User with OK ACL can request", func() {
			ctx = auth.WithState(ctx, &authtest.FakeState{
				Identity: okACLUser,
			})
			ok, err := CanRequest(ctx, project, &mockConfigProvider{})
			So(err, ShouldBeNil)
			So(ok, ShouldBeTrue)
		})

		Convey("Anonymous users cannot request", func() {
			ctx = auth.WithState(ctx, &authtest.FakeState{
				Identity: identity.AnonymousIdentity,
			})
			ok, err := CanRequest(ctx, project, &mockConfigProvider{})
			So(err, ShouldBeNil)
			So(ok, ShouldBeFalse)
		})
	})
}
