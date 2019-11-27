// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package datastore

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/chromiumos/infra/proto/go/lab"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
)

func mockServo(servoHost string) *lab.Servo {
	return &lab.Servo{
		ServoHostname: servoHost,
		ServoPort:     8888,
		ServoSerial:   "SERVO1",
		ServoType:     "v3",
	}
}
func mockDut(hostname, id, servoHost string) *lab.ChromeOSDevice {
	return &lab.ChromeOSDevice{
		Id: &lab.ChromeOSDeviceID{
			Value: id,
		},
		Device: &lab.ChromeOSDevice_Dut{
			Dut: &lab.DeviceUnderTest{
				Hostname: hostname,
				Peripherals: &lab.Peripherals{
					Servo: mockServo(servoHost),
				},
			},
		},
	}
}

func mockLabstation(hostname, id string) *lab.ChromeOSDevice {
	return &lab.ChromeOSDevice{
		Id: &lab.ChromeOSDeviceID{
			Value: id,
		},
		Device: &lab.ChromeOSDevice_Labstation{
			Labstation: &lab.Labstation{
				Hostname: hostname,
				Servos:   []*lab.Servo{mockServo(hostname)},
			},
		},
	}
}

func TestAddDevice(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	devsToAdd := []*lab.ChromeOSDevice{
		mockDut("dut1", "", "labstation1"),
		mockLabstation("labstation1", "ASSET_ID_123"),
	}
	Convey("AddDevice with adding 2 new devices", t, func() {
		dsResp, err := AddDevices(ctx, devsToAdd)
		if err != nil {
			t.Fatal(err)
		}
		So(dsResp.PassedDevices, ShouldHaveLength, len(devsToAdd))
		So(dsResp.FailedDevices, ShouldHaveLength, 0)
		want := []string{
			devsToAdd[0].GetDut().GetHostname(),
			devsToAdd[1].GetLabstation().GetHostname(),
		}
		got := make([]string, len(devsToAdd))
		for i, did := range dsResp.PassedDevices {
			d := DeviceEntity{ID: did, Parent: fakeAcestorKey(ctx)}
			if err := datastore.Get(ctx, &d); err != nil {
				t.Errorf("cannot get device by id %s: %v", did, err)
			}
			got[i] = d.Hostname
		}
		So(got, ShouldResemble, want)
		So(devsToAdd[0].GetId().GetValue(), ShouldNotEqual, "")
		So(devsToAdd[1].GetId().GetValue(), ShouldEqual, "ASSET_ID_123")
	})
}

func TestAddDevice_with_existing(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	devsToAdd1 := []*lab.ChromeOSDevice{
		mockDut("dut1", "ID_PASS1", "labstation1"),
	}
	devsToAdd2 := []*lab.ChromeOSDevice{
		mockDut("dut1", "ID_FAIL", "labstation1"),
		mockDut("dut2", "ID_PASS2", "labstation1"),
	}

	Convey("AddDevice with adding an existing device", t, func() {
		_, err := AddDevices(ctx, devsToAdd1)
		if err != nil {
			t.Fatal(err)
		}
		// Force update since the fake datastore simulates update latency.
		datastore.GetTestable(ctx).Consistent(true)

		dsResp, _ := AddDevices(ctx, devsToAdd2)
		So(dsResp.PassedDevices, ShouldHaveLength, 1)
		So(dsResp.FailedDevices, ShouldHaveLength, 1)

		So(dsResp.PassedDevices[0], ShouldEqual, "ID_PASS2")
		So(dsResp.FailedDevices[0], ShouldEqual, "ID_FAIL")
	})
}
