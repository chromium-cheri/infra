// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	api "infra/unifiedfleet/api/v1/rpc"
)

func TestIsPublicChromiumTest(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("Is Public Chromium Test", t, func() {
		Convey("Private test name and public auth group member", func() {
			ctx := auth.WithState(ctx, &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})
			isPublicTest, err := IsPublicChromiumTest(ctx, &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"private"},
			})

			So(err, ShouldBeNil)
			So(isPublicTest, ShouldEqual, true)
		})
		Convey("Public test name and not a public auth group member", func() {
			ctx := auth.WithState(ctx, &authtest.FakeState{
				Identity: "user:abc@def.com",
			})
			isPublicTest, err := IsPublicChromiumTest(ctx, &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
			})

			So(err, ShouldBeNil)
			So(isPublicTest, ShouldEqual, true)
		})
		Convey("Private test name and not a public auth group member", func() {
			ctx := auth.WithState(ctx, &authtest.FakeState{
				Identity: "user:abc@def.com",
			})
			isPublicTest, err := IsPublicChromiumTest(ctx, &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"private"},
			})

			So(err, ShouldBeNil)
			So(isPublicTest, ShouldEqual, false)
		})
	})
}

func TestIsValidPublicChromiumTest(t *testing.T) {
	t.Parallel()
	ctx := auth.WithState(testingContext(), &authtest.FakeState{
		Identity:       "user:abc@def.com",
		IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
	})
	Convey("Is Valid Public Chromium Test", t, func() {
		Convey("happy path", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames:       []string{"tast.lacros"},
				Board:           "eve",
				SecondaryBoards: []string{"kevin"},
				Models:          []string{"eve"},
				SecondaryModels: []string{"kevin"},
				Image:           "R100-14495.0.0-rc1",
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldBeNil)
		})
		Convey("Private test name and public auth group member", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"private"},
				Board:     "eve",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "Test name not present in the allowlist")
		})
		Convey("Public test name and not a public auth group member", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Board:     "eve",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}
			newCtx := auth.WithState(ctx, &authtest.FakeState{
				Identity: "user:abc@def.com",
			})

			err := IsValidPublicChromiumTest(newCtx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "not a member")
		})
		Convey("Private test name and not a public auth group member", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"private"},
				Board:     "eve",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}
			ctx := auth.WithState(ctx, &authtest.FakeState{
				Identity: "user:abc@def.com",
			})

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "not a member")
		})
		Convey("Public test and private board", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Board:     "private",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "cannnot run public chromium tests on a private board")
		})
		Convey("Public test and private secondary board", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames:       []string{"tast.lacros"},
				Board:           "eve",
				Models:          []string{"eve"},
				Image:           "R100-14495.0.0-rc1",
				SecondaryBoards: []string{"private"},
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "cannnot run public chromium tests on a private board")
		})
		Convey("Public test and private model", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Board:     "eve",
				Models:    []string{"private"},
				Image:     "R100-14495.0.0-rc1",
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "cannnot run public chromium tests on a private model")
		})
		Convey("Public test and private secondary model", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames:       []string{"tast.lacros"},
				Board:           "eve",
				Models:          []string{"eve"},
				SecondaryModels: []string{"private"},
				Image:           "R100-14495.0.0-rc1",
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "cannnot run public chromium tests on a private model")
		})
		Convey("Public test and incorrect image", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames:       []string{"tast.lacros"},
				Board:           "eve",
				Models:          []string{"eve"},
				SecondaryModels: []string{"kevin"},
				Image:           "R100-14495.0.0-rc1-abcd",
			}

			err := IsValidPublicChromiumTest(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "Image name not present in the allowlist")
		})
	})
}
