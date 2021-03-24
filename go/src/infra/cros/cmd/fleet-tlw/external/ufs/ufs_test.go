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
							Pools:    []string{"DUT_POOL_QUOTA", "hotrod"},
							Peripherals: &ufschromeoslab.Peripherals{
								Servo: &ufschromeoslab.Servo{
									ServoHostname: "test_servo",
									ServoPort:     int32(9999),
									ServoSerial:   "test_servo_serial",
									ServoType:     "v3",
								},
								Chameleon: &ufschromeoslab.Chameleon{
									ChameleonPeripherals: []ufschromeoslab.ChameleonType{
										ufschromeoslab.ChameleonType_CHAMELEON_TYPE_BT_BLE_HID,
										ufschromeoslab.ChameleonType_CHAMELEON_TYPE_BT_PEER,
									},
									AudioBoard: true,
								},
								Rpm: &ufschromeoslab.OSRPM{
									PowerunitName:   "test_power_unit_name",
									PowerunitOutlet: "test_power_unit_outlet",
								},
								ConnectedCamera: []*ufschromeoslab.Camera{
									{
										CameraType: ufschromeoslab.CameraType_CAMERA_HUDDLY,
									},
									{
										CameraType: ufschromeoslab.CameraType_CAMERA_PTZPRO2,
									},
								},
								Audio: &ufschromeoslab.Audio{
									AudioBox: true,
									Atrus:    true,
								},

								Touch: &ufschromeoslab.Touch{
									Mimo: true,
								},
								Carrier:   "att",
								Camerabox: false,
								CameraboxInfo: &ufschromeoslab.Camerabox{
									Facing: ufschromeoslab.Camerabox_FACING_BACK,
								},
								Chaos: true,
								Cable: []*ufschromeoslab.Cable{
									{
										Type: ufschromeoslab.CableType_CABLE_AUDIOJACK,
									},
									{
										Type: ufschromeoslab.CableType_CABLE_USBAUDIO,
									},
									{
										Type: ufschromeoslab.CableType_CABLE_USBPRINTING,
									},
									{
										Type: ufschromeoslab.CableType_CABLE_HDMIAUDIO,
									},
								},
								SmartUsbhub: true,
							},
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

var mockLabstation = &ufspb.MachineLSE{
	Name:     "test-labstation",
	Hostname: "test-labstation",
	Machines: []string{"test-machine-labstation"},
	Lse: &ufspb.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
			ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
				DeviceLse: &ufspb.ChromeOSDeviceLSE{
					Device: &ufspb.ChromeOSDeviceLSE_Labstation{
						Labstation: &ufschromeoslab.Labstation{
							Hostname: "test-labstation",
							Servos: []*ufschromeoslab.Servo{{
								ServoHostname: "test-labstation",
								ServoPort:     int32(9999),
								ServoSerial:   "test_servo_serial",
								ServoType:     "v3",
							}},
							Rpm: &ufschromeoslab.OSRPM{
								PowerunitName:   "test_power_unit_name",
								PowerunitOutlet: "test_power_unit_outlet3",
							},
							Pools: []string{"labstation_main"},
						},
					},
				},
			},
		},
	},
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
	if in.GetName() == ufsutil.AddPrefix(ufsutil.MachineLSECollection, "test-labstation") {
		mockLabstationCopy := proto.Clone(mockLabstation).(*ufspb.MachineLSE)
		mockLabstationCopy.Name = ufsutil.AddPrefix(ufsutil.MachineLSECollection, mockLabstationCopy.Name)
		return mockLabstationCopy, nil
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

		Convey("Get licenses of non existent device", func() {
			res := GetUFSDeviceLicenses(tf.C, &fakeUFSClient{}, "ghost")
			So(res, ShouldNotBeNil)
			So(res, ShouldHaveLength, 1)
			So(res[0].Hostname, ShouldEqual, "ghost")
			So(res[0].Licenses, ShouldBeNil)
			So(res[0].Error.Error(), ShouldContainSubstring, "No licenses found for hostname ghost")
		})
	})
}
