// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
	fleet "infra/unifiedfleet/api/v1/proto"
	chromeosLab "infra/unifiedfleet/api/v1/proto/chromeos/lab"
	. "infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/registration"
)

func mockDutMachineLSE() *fleet.MachineLSE {
	dut := &chromeosLab.DeviceUnderTest{
		Hostname: "chromeOSDUT",
	}
	device := &fleet.ChromeOSDeviceLSE_Dut{
		Dut: dut,
	}
	deviceLse := &fleet.ChromeOSDeviceLSE{
		Device: device,
	}
	chromeosLse := &fleet.ChromeOSMachineLSE_DeviceLse{
		DeviceLse: deviceLse,
	}
	chromeOSMachineLse := &fleet.ChromeOSMachineLSE{
		ChromeosLse: chromeosLse,
	}
	lse := &fleet.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: chromeOSMachineLse,
	}
	return &fleet.MachineLSE{
		Name: "Sample-DUT-MachineLSE",
		Lse:  lse,
	}
}

func mockLabstationMachineLSE() *fleet.MachineLSE {
	labstation := &chromeosLab.Labstation{
		Hostname: "Sample-Labstation-MachineLSE",
	}
	device := &fleet.ChromeOSDeviceLSE_Labstation{
		Labstation: labstation,
	}
	deviceLse := &fleet.ChromeOSDeviceLSE{
		Device: device,
	}
	chromeosLse := &fleet.ChromeOSMachineLSE_DeviceLse{
		DeviceLse: deviceLse,
	}
	chromeOSMachineLse := &fleet.ChromeOSMachineLSE{
		ChromeosLse: chromeosLse,
	}
	lse := &fleet.MachineLSE_ChromeosMachineLse{
		ChromeosMachineLse: chromeOSMachineLse,
	}
	return &fleet.MachineLSE{
		Name: "Sample-Labstation-MachineLSE",
		Lse:  lse,
	}
}

func TestCreateMachineLSE(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("CreateMachineLSE", t, func() {
		Convey("Create new machineLSE with non existing machines", func() {
			machineLSE1 := &fleet.MachineLSE{
				Name:     "machinelse-1",
				Machines: []string{"machine-1", "machine-2"},
			}
			resp, err := CreateMachineLSE(ctx, machineLSE1)
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, CannotCreate)
		})
		Convey("Create new machineLSE with existing machines", func() {
			machine1 := &fleet.Machine{
				Name: "machine-1",
			}
			mresp, merr := registration.CreateMachine(ctx, machine1)
			So(merr, ShouldBeNil)
			So(mresp, ShouldResembleProto, machine1)

			machineLSE2 := &fleet.MachineLSE{
				Name:     "machinelse-2",
				Machines: []string{"machine-1"},
			}
			resp, err := CreateMachineLSE(ctx, machineLSE2)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, machineLSE2)
		})
	})
}

func TestCreateMachineLSEDUT(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("CreateMachineLSE for a DUT", t, func() {
		Convey("Create existing machineLSE DUT", func() {
			dutMachinelse := mockDutMachineLSE()
			resp, err := CreateMachineLSE(ctx, dutMachinelse)
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, dutMachinelse)

			resp, err = CreateMachineLSE(ctx, dutMachinelse)
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, AlreadyExists)
		})

		Convey("Create machineLSE DUT with non-existent Labstation", func() {
			servo1 := &chromeosLab.Servo{
				ServoHostname: "BlueLabstation",
				ServoPort:     12,
			}
			peripherals1 := &chromeosLab.Peripherals{
				Servo: servo1,
			}
			dutMachinelse1 := mockDutMachineLSE()
			dutMachinelse1.Name = "DUTmachinelse-1"
			dutMachinelse1.GetChromeosMachineLse().GetDeviceLse().GetDut().Peripherals = peripherals1
			resp, err := CreateMachineLSE(ctx, dutMachinelse1)
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "not found in the system")
		})

		Convey("Create machineLSE with already assigned ServoHostname and ServoPort", func() {
			labstationMachinelse1 := mockLabstationMachineLSE()
			labstationMachinelse1.Name = "RedLabstation"
			resp, err := CreateMachineLSE(ctx, labstationMachinelse1)
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, labstationMachinelse1)

			servo2 := &chromeosLab.Servo{
				ServoHostname: "RedLabstation",
				ServoPort:     22,
			}
			peripherals2 := &chromeosLab.Peripherals{
				Servo: servo2,
			}
			dutMachinelse2 := mockDutMachineLSE()
			dutMachinelse2.Name = "DUTmachinelse-1"
			dutMachinelse2.GetChromeosMachineLse().GetDeviceLse().GetDut().Peripherals = peripherals2
			resp, err = CreateMachineLSE(ctx, dutMachinelse2)
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, dutMachinelse2)

			servo3 := &chromeosLab.Servo{
				ServoHostname: "RedLabstation",
				ServoPort:     22,
			}
			peripherals3 := &chromeosLab.Peripherals{
				Servo: servo3,
			}
			dutMachinelse3 := mockDutMachineLSE()
			dutMachinelse3.Name = "DUTmachinelse-3"
			dutMachinelse3.GetChromeosMachineLse().GetDeviceLse().GetDut().Peripherals = peripherals3
			resp, err = CreateMachineLSE(ctx, dutMachinelse3)
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "already in use")
		})
	})
}

func TestCreateMachineLSELabstation(t *testing.T) {
	t.Parallel()
	ctx := testingContext()
	Convey("CreateMachineLSE for a Labstation", t, func() {
		Convey("Create machineLSE Labstation with Servo Info", func() {
			labstationMachinelse1 := mockLabstationMachineLSE()
			labstationMachinelse1.Name = "RedLabstation"
			servos := make([]*chromeosLab.Servo, 0, 0)
			servo := &chromeosLab.Servo{
				ServoHostname: "RedLabstation",
				ServoPort:     22,
			}
			servos = append(servos, servo)
			labstationMachinelse1.GetChromeosMachineLse().GetDeviceLse().GetLabstation().Servos = servos
			resp, err := CreateMachineLSE(ctx, labstationMachinelse1)
			So(resp, ShouldBeNil)
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "not allowed to add Servo")
		})
		Convey("Create machineLSE Labstation without Servo Info", func() {
			labstationMachinelse1 := mockLabstationMachineLSE()
			labstationMachinelse1.Name = "RedLabstation"
			resp, err := CreateMachineLSE(ctx, labstationMachinelse1)
			So(resp, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, labstationMachinelse1)
		})
	})
}
