// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ufs

import (
	"context"
	"testing"

	"infra/cros/cmd/fleet-tlw/external"
	"infra/cros/cmd/fleet-tlw/fake"
	ufschromeoslab "infra/unifiedfleet/api/v1/models/chromeos/lab"

	"github.com/golang/mock/gomock"
	"github.com/golang/protobuf/proto"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/appengine/gaetesting"
)

type testFixture struct {
	T *testing.T
	C context.Context
}

func newTestFixtureWithContext(ctx context.Context, t *testing.T) (testFixture, func()) {
	tf := testFixture{T: t, C: ctx}
	mc := gomock.NewController(t)
	validate := func() {
		mc.Finish()
	}
	return tf, validate
}

func testingContext() context.Context {
	c := gaetesting.TestingContextWithAppID("dev~infra-fleet-tlw")
	return c
}

func TestGetUFSMachineLSEsByHostnames(t *testing.T) {
	t.Parallel()
	Convey("GetUFSMachineLSEsByHostnames", t, func() {
		ctx := testingContext()
		ctx = external.WithTestingContext(ctx)
		ufsClient, _ := GetUFSClient(ctx)
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		Convey("Happy path - 2 passed", func() {
			lses := GetUFSMachineLSEsByHostnames(tf.C, ufsClient, []string{"test-dut", "test-labstation"})
			So(lses, ShouldHaveLength, 2)
			for _, l := range lses {
				lse := l.LSE
				So(l.Error, ShouldBeNil)

				if lse.GetChromeosMachineLse().GetDeviceLse().GetDut() != nil {
					So(lse.Hostname, ShouldEqual, "test-dut")
					nb, err := proto.Marshal(lse.GetChromeosMachineLse().GetDeviceLse().GetDut())
					So(err, ShouldBeNil)
					ob, err := proto.Marshal(fake.GetMockDUT().GetChromeosMachineLse().GetDeviceLse().GetDut())
					So(err, ShouldBeNil)
					So(nb, ShouldResemble, ob)
				} else {
					So(lse.Hostname, ShouldEqual, "test-labstation")
					nb, err := proto.Marshal(lse.GetChromeosMachineLse().GetDeviceLse().GetLabstation())
					So(err, ShouldBeNil)
					ob, err := proto.Marshal(fake.GetMockLabstation().GetChromeosMachineLse().GetDeviceLse().GetLabstation())
					So(err, ShouldBeNil)
					So(nb, ShouldResemble, ob)
				}
			}
		})

		Convey("Get non existing device", func() {
			lses := GetUFSMachineLSEsByHostnames(tf.C, ufsClient, []string{"test-dut", "test-labstation", "ghost"})
			So(lses, ShouldHaveLength, 3)
			So(lses[0].Error, ShouldBeNil)
			So(lses[1].Error, ShouldBeNil)
			So(lses[2].Error.Error(), ShouldContainSubstring, "No MachineLSE found")
		})
	})
}

func TestGetUFSDeviceLicenses(t *testing.T) {
	t.Parallel()

	Convey("GetUFSDeviceLicenses", t, func() {
		ctx := testingContext()
		ctx = external.WithTestingContext(ctx)
		ufsClient, _ := GetUFSClient(ctx)
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		Convey("Happy path", func() {
			res := GetUFSDeviceLicenses(tf.C, ufsClient, []string{"test-dut"})
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Hostname, ShouldEqual, "test-dut")
			So(res[0].Licenses, ShouldNotBeNil)
			So(res[0].Error, ShouldBeNil)
			So(res[0].Licenses, ShouldHaveLength, 1)
			So(res[0].Licenses[0].GetName(), ShouldEqual, "test-windows-10-pro-license")
			So(res[0].Licenses[0].GetType(), ShouldEqual, tls.License_WINDOWS_10_PRO)
		})

		Convey("Get licenses of non existent device", func() {
			res := GetUFSDeviceLicenses(tf.C, ufsClient, []string{"ghost"})
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Hostname, ShouldEqual, "ghost")
			So(res[0].Licenses, ShouldBeNil)
			So(res[0].Error.Error(), ShouldContainSubstring, "No licenses found for hostname ghost")
		})
	})
}

func TestCopyUFSLicensesToTLSLicenses(t *testing.T) {
	Convey("Verify CopyUFSLicensesToTLSLicenses", t, func() {
		Convey("Happy path", func() {
			ufsLicenses := []*ufschromeoslab.License{
				fake.GetMockWin10ProLicense(),
				fake.GetMockMsOfficeLicense(),
				fake.GetMockUnspecifiedLicense(),
			}
			tlsLicenses := CopyUFSLicensesToTLSLicenses(ufsLicenses)
			So(tlsLicenses, ShouldHaveLength, 3)
			So(tlsLicenses[0].GetName(), ShouldEqual, ufsLicenses[0].GetIdentifier())
			So(tlsLicenses[0].GetType(), ShouldEqual, tls.License_WINDOWS_10_PRO)
			So(tlsLicenses[1].GetName(), ShouldEqual, ufsLicenses[1].GetIdentifier())
			So(tlsLicenses[1].GetType(), ShouldEqual, tls.License_MS_OFFICE_STANDARD)
			So(tlsLicenses[2].GetName(), ShouldEqual, ufsLicenses[2].GetIdentifier())
			So(tlsLicenses[2].GetType(), ShouldEqual, tls.License_TYPE_UNSPECIFIED)
		})
	})
}
