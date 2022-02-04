package frontend

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	api "infra/unifiedfleet/api/v1/rpc"
)

func TestGetPublicChromiumTestStatus(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	tf, validate := newTestFixtureWithContext(ctx, t)
	defer validate()
	Convey("Check Fleet Policy For Tests", t, func() {
		Convey("happy path", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Board:     "eve",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})

			res, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
			So(err, ShouldBeNil)
			So(res.IsTestValid, ShouldEqual, true)
		})
		Convey("Private test name and public auth group member", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"private"},
				Board:     "eve",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})

			_, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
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
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity: "user:abc@def.com",
			})

			_, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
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
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity: "user:abc@def.com",
			})

			res, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
			So(err, ShouldBeNil)
			So(res.IsTestValid, ShouldEqual, true)
		})
		Convey("Missing Test names", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{},
				Board:     "eve",
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})

			_, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, api.EmptyTestNames)
		})
		Convey("Missing Board", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Models:    []string{"eve"},
				Image:     "R100-14495.0.0-rc1",
			}
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})

			_, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, api.EmptyBoard)
		})
		Convey("Missing Models", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Board:     "eve",
				Image:     "R100-14495.0.0-rc1",
			}
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})

			_, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, api.EmptyModel)
		})
		Convey("Missing Image", func() {
			req := &api.CheckFleetTestsPolicyRequest{
				TestNames: []string{"tast.lacros"},
				Board:     "eve",
				Models:    []string{"eve"},
			}
			ctx := auth.WithState(context.Background(), &authtest.FakeState{
				Identity:       "user:abc@def.com",
				IdentityGroups: []string{"public-chromium-in-chromeos-builders"},
			})

			_, err := tf.Fleet.CheckFleetTestsPolicy(ctx, req)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, api.EmptyImage)
		})
	})
}
