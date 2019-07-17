// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"fmt"
	"sort"
	"testing"

	"github.com/golang/protobuf/proto"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/chromiumos/infra/proto/go/device"
	"go.chromium.org/chromiumos/infra/proto/go/lab"
)

var platformLink = &device.PlatformId{
	Value: "link",
}

var modelLink = &device.ModelId{
	Value: "link",
}

func TestAddDevice(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	dutsToAdd := []*lab.DeviceUnderTest{
		mockDevice("chromeos1-row2-rack3-host1", "serial1", "chromeos1-row2-rack3-host1-servo1"),
		mockDevice("chromeos1-row2-rack3-host2", "serial2", "chromeos1-row2-rack3-host2-servo1"),
	}
	Convey("AddDevice with adding 2 duts", t, func() {
		dsResp, err := AddDevices(ctx, dutsToAdd)
		if err != nil {
			t.Fatal(err)
		}
		So(dsResp.SuccessfulUpdates, ShouldHaveLength, len(dutsToAdd))
		So(dsResp.FailedUpdates, ShouldHaveLength, 0)
		want := []string{
			dutsToAdd[0].GetDeviceIdentifiers().GetHostname(),
			dutsToAdd[1].GetDeviceIdentifiers().GetHostname(),
		}
		got := make([]string, 0, len(dutsToAdd))
		for _, did := range dsResp.SuccessfulUpdates {
			d := Device{ID: did}
			if err := datastore.Get(ctx, &d); err != nil {
				t.Errorf("cannot get device by id %s: %v", did, err)
			}
			got = append(got, d.Hostname)
		}
		sortString(want)
		sortString(got)
		So(want, ShouldResemble, got)
	})
}

func TestAddDevice_with_generator(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	generator := func(s string) string {
		return fmt.Sprintf("device_%s", s)
	}
	dutsToAdd := []*lab.DeviceUnderTest{
		mockDevice("chromeos1-row2-rack3-host3", "serial_pass", "chromeos1-row2-rack3-host3-servo1"),
		mockDevice("chromeos1-row2-rack3-host3", "serial_fail", "chromeos1-row2-rack3-host3-servo1"),
	}
	Convey("addDevice with 1 existing DUT in inventory", t, func() {
		dsResp, err := addDevices(ctx, dutsToAdd, generator)
		So(dsResp.SuccessfulUpdates, ShouldHaveLength, 1)
		So(dsResp.FailedUpdates, ShouldHaveLength, 1)

		sid := dsResp.SuccessfulUpdates[0]
		fid := dsResp.FailedUpdates[0]
		So(sid, ShouldEqual, fid)

		sd := Device{ID: sid}
		if err := datastore.Get(ctx, &sd); err != nil {
			t.Errorf("fail to get successful device by id %s", sid)
		}
		sn, err := getSerialNumber(&sd)
		if err != nil {
			t.Errorf("fail to get serial number for device %s: %s", sd.ID, err.Error())
		}
		So(sn, ShouldEqual, "serial_pass")
	})
}

func TestGetDeviceByID(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	dutsToAdd := []*lab.DeviceUnderTest{
		mockDevice("host1", "serial1", "host1-servo1"),
		mockDevice("host2", "serial2", "host2-servo1"),
	}
	Convey("GetDevice by ID", t, func() {
		dsResp, err := AddDevices(ctx, dutsToAdd)
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{string(dsResp.SuccessfulUpdates[0])}
		ds, err := GetDevicesByID(ctx, ids)
		So(err, ShouldBeNil)
		So(ds, ShouldHaveLength, 1)
		sn, err := getSerialNumber(ds[0])
		if err != nil {
			t.Errorf("fail to get serial number for device %s: %s", ds[0].ID, err.Error())
		}
		So(sn, ShouldEqual, "serial1")
	})
}

func TestGetDeviceByHostname(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	dutsToAdd := []*lab.DeviceUnderTest{
		mockDevice("host3", "serial3", "host3-servo1"),
		mockDevice("host4", "serial4", "host4-servo1"),
	}
	Convey("GetDevice by hostname", t, func() {
		dsResp, err := AddDevices(ctx, dutsToAdd)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(dsResp.Logs)
		So(dsResp.SuccessfulUpdates, ShouldHaveLength, len(dutsToAdd))
		So(dsResp.FailedUpdates, ShouldHaveLength, 0)
		hostnames := []string{"host3"}
		ds, dsResp, err := GetDevicesByHostname(ctx, hostnames)
		fmt.Println(dsResp.Logs)
		So(err, ShouldBeNil)
		So(ds, ShouldHaveLength, 1)
		So(dsResp.FailedUpdates, ShouldHaveLength, 0)
		sn, err := getSerialNumber(ds[0])
		if err != nil {
			t.Errorf("fail to get serial number for device %s: %s", ds[0].ID, err.Error())
		}
		So(sn, ShouldEqual, "serial3")
	})
}

func TestDeleteDevice(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	dutsToAdd := []*lab.DeviceUnderTest{
		mockDevice("delete-host1", "serial1", "delete-host1-servo1"),
		mockDevice("delete-host2", "serial2", "delete-host2-servo1"),
	}
	Convey("DeleteDevice deletes 1 device", t, func() {
		dsResp, err := AddDevices(ctx, dutsToAdd)
		if err != nil {
			t.Fatal(err)
		}
		So(dsResp.SuccessfulUpdates, ShouldHaveLength, len(dutsToAdd))
		So(dsResp.FailedUpdates, ShouldHaveLength, 0)
		hostnames := []string{"delete-host1"}
		ds, dsResp, err := GetDevicesByHostname(ctx, hostnames)
		So(err, ShouldBeNil)
		So(ds, ShouldHaveLength, 1)
		DeleteDevices(ctx, ds)
		ds2, dsResp2, err := GetDevicesByHostname(ctx, hostnames)
		So(err, ShouldNotBeNil)
		So(ds2, ShouldHaveLength, 0)
		So(dsResp2.SuccessfulUpdates, ShouldHaveLength, 0)
	})
}

func TestUpdateDevice(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	datastore.GetTestable(ctx).Consistent(true)
	dutsToAdd := []*lab.DeviceUnderTest{
		mockDevice("update-host1", "serial1", "update-host1-servo1"),
		mockDevice("update-host2", "serial2", "update-host2-servo1"),
	}
	Convey("UpdateDevice updates 1 device", t, func() {
		_, err := AddDevices(ctx, dutsToAdd)
		if err != nil {
			t.Fatal(err)
		}
		hostnames := []string{"update-host1"}
		ds, dsResp, err := GetDevicesByHostname(ctx, hostnames)
		So(err, ShouldBeNil)
		So(ds, ShouldHaveLength, 1)
		So(dsResp.SuccessfulUpdates, ShouldHaveLength, 1)

		// update serial number
		updatedSN := "serial-after-update"
		d, err := setSerialNumber(ds[0], updatedSN)
		if err != nil {
			t.Errorf("fail to set serial number for device %s: %s", ds[0].ID, err.Error())
		}
		updateResp, err := UpdateDevices(ctx, []*Device{d})
		So(err, ShouldBeNil)
		So(updateResp.SuccessfulUpdates, ShouldHaveLength, 1)
		successfulDeviceID := string(updateResp.SuccessfulUpdates[0])
		updatedDs, err := GetDevicesByID(ctx, []string{successfulDeviceID})
		if err != nil {
			t.Errorf("fail to get devices by ID %s: %s", successfulDeviceID, err.Error())
		}
		sn, err := getSerialNumber(updatedDs[0])
		if err != nil {
			t.Errorf("fail to get serial number for device %s: %s", updatedDs[0].ID, err.Error())
		}
		So(sn, ShouldEqual, updatedSN)
	})
}

func mockDevice(hostname string, serial string, servoHost string) *lab.DeviceUnderTest {
	return &lab.DeviceUnderTest{
		DeviceIdentifiers: &lab.DeviceIdentifiers{
			Hostname:     hostname,
			SerialNumber: serial,
			DeviceConfigId: &device.ConfigId{
				PlatformId: platformLink,
				ModelId:    modelLink,
			},
		},
		Peripherals: &lab.Peripherals{
			Servo: &lab.Servo{
				ServoHostname: servoHost,
				ServoPort:     8888,
				ServoSerial:   "SERVO1",
				ServoType:     lab.ServoType_SERVO_V3,
			},
		},
	}
}

func sortString(d []string) {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
}

func getSerialNumber(d *Device) (string, error) {
	var lc lab.DeviceUnderTest
	if err := proto.Unmarshal(d.LabConfig, &lc); err != nil {
		return "", errors.Annotate(err, "fail to unmarshal lab config for device %s", d.ID).Err()
	}
	return lc.GetDeviceIdentifiers().GetSerialNumber(), nil
}

func setSerialNumber(d *Device, sn string) (*Device, error) {
	var lc lab.DeviceUnderTest
	if err := proto.Unmarshal(d.LabConfig, &lc); err != nil {
		return nil, errors.Annotate(err, "fail to unmarshal lab config for device %s", d.ID).Err()
	}
	lc.GetDeviceIdentifiers().SerialNumber = sn
	newLc, err := proto.Marshal(&lc)
	if err != nil {
		return nil, errors.Annotate(err, "fail to marshal updated lab config %v", lc).Err()
	}
	d.LabConfig = newLc
	return d, nil
}
