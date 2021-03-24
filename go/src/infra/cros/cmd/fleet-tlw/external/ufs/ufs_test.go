// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ufs

import (
	"context"
	"errors"
	"testing"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufschromeoslab "infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	ufsutil "infra/unifiedfleet/app/util"

	"github.com/golang/mock/gomock"
	"github.com/golang/protobuf/proto"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/appengine/gaetesting"
	"google.golang.org/grpc"
)

/** Mocks for UFS tests START **/

var mockDUT = &ufspb.MachineLSE{
	Name:     "test-dut",
	Hostname: "test-dut",
	Machines: []string{"test-machine-dut"},
	Lse: &ufspb.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
			ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
				DeviceLse: &ufspb.ChromeOSDeviceLSE{
					Device: &ufspb.ChromeOSDeviceLSE_Dut{
						Dut: &ufschromeoslab.DeviceUnderTest{
							Hostname: "test-dut",
							Licenses: []*ufschromeoslab.License{mockWin10ProLicense},
						},
					},
				},
			},
		},
	},
	Zone:          "ZONE_CHROMEOS6",
	ResourceState: ufspb.State_STATE_REGISTERED,
}

var mockDUTNoLicense = &ufspb.MachineLSE{
	Name:     "test-dut-2",
	Hostname: "test-dut-2",
	Machines: []string{"test-machine-dut-2"},
	Lse: &ufspb.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
			ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
				DeviceLse: &ufspb.ChromeOSDeviceLSE{
					Device: &ufspb.ChromeOSDeviceLSE_Dut{
						Dut: &ufschromeoslab.DeviceUnderTest{
							Hostname: "test-dut-2",
						},
					},
				},
			},
		},
	},
	Zone:          "ZONE_CHROMEOS6",
	ResourceState: ufspb.State_STATE_REGISTERED,
}

var mockWin10ProLicense = &ufschromeoslab.License{
	Identifier: "test-windows-10-pro-license",
	Type:       ufschromeoslab.LicenseType_LICENSE_TYPE_WINDOWS_10_PRO,
}

var mockMsOfficeLicense = &ufschromeoslab.License{
	Identifier: "test-ms-office-license",
	Type:       ufschromeoslab.LicenseType_LICENSE_TYPE_MS_OFFICE_STANDARD,
}

var mockUnspecifiedLicense = &ufschromeoslab.License{
	Identifier: "test-unspecified-license",
	Type:       ufschromeoslab.LicenseType_LICENSE_TYPE_UNSPECIFIED,
}

type fakeUFSClient struct {
	ufsapi.FleetClient
}

// GetMachineLSE mocks the GetMachineLSE api from UFS.
func (ic *fakeUFSClient) GetMachineLSE(ctx context.Context, in *ufsapi.GetMachineLSERequest, opts ...grpc.CallOption) (*ufspb.MachineLSE, error) {
	if in.GetName() == ufsutil.AddPrefix(ufsutil.MachineLSECollection, "test-dut") {
		mockDUTCopy := proto.Clone(mockDUT).(*ufspb.MachineLSE)
		mockDUTCopy.Name = ufsutil.AddPrefix(ufsutil.MachineLSECollection, mockDUTCopy.Name)
		return mockDUTCopy, nil
	}
	if in.GetName() == ufsutil.AddPrefix(ufsutil.MachineLSECollection, "test-dut-2") {
		mockDUTNoLicenseCopy := proto.Clone(mockDUTNoLicense).(*ufspb.MachineLSE)
		mockDUTNoLicenseCopy.Name = ufsutil.AddPrefix(ufsutil.MachineLSECollection, mockDUTNoLicenseCopy.Name)
		return mockDUTNoLicenseCopy, nil
	}
	return nil, errors.New("No MachineLSE found")
}

/** Mocks for UFS tests END **/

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

func TestGetUFSDeviceLicenses(t *testing.T) {
	t.Parallel()

	Convey("GetUFSDeviceLicenses", t, func() {
		ctx := testingContext()
		tf, validate := newTestFixtureWithContext(ctx, t)
		defer validate()
		Convey("Happy path", func() {
			res := GetUFSDeviceLicenses(tf.C, &fakeUFSClient{}, "test-dut")
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Hostname, ShouldEqual, "test-dut")
			So(res[0].Licenses, ShouldNotBeNil)
			So(res[0].Error, ShouldBeNil)
			So(res[0].Licenses, ShouldHaveLength, 1)
			So(res[0].Licenses[0].GetName(), ShouldEqual, "test-windows-10-pro-license")
			So(res[0].Licenses[0].GetType(), ShouldEqual, tls.License_WINDOWS_10_PRO)
		})

		Convey("Get the licenses of a device with no licenses", func() {
			res := GetUFSDeviceLicenses(tf.C, &fakeUFSClient{}, "test-dut-2")
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Hostname, ShouldEqual, "test-dut-2")
			So(res[0].Licenses, ShouldBeNil)
			So(res[0].Error, ShouldBeNil)
		})

		Convey("Get licenses of non existent device", func() {
			res := GetUFSDeviceLicenses(tf.C, &fakeUFSClient{}, "ghost")
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Hostname, ShouldEqual, "ghost")
			So(res[0].Licenses, ShouldBeNil)
			So(res[0].Error.Error(), ShouldContainSubstring, "No MachineLSE found for hostname ghost")
		})
	})
}
