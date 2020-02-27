// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"fmt"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"

	lab "go.chromium.org/chromiumos/infra/proto/go/lab"

	apibq "infra/appengine/cros/lab_inventory/api/bigquery"
)

// DeviceOpResult is the common response of all device-related datastore
// functions.
type DeviceOpResult struct {
	Data      proto.Message
	Entity    *DeviceEntity
	Err       error
	Timestamp time.Time
}

func (d *DeviceOpResult) logError(err error) {
	d.Err = err
	d.Timestamp = time.Now().UTC()
}

// DeviceOpResults is a list of DeviceOpResult.
type DeviceOpResults []DeviceOpResult

func (rs DeviceOpResults) filter(f func(*DeviceOpResult) bool) []DeviceOpResult {
	result := make([]DeviceOpResult, 0, len(rs))
	for _, r := range rs {
		if f(&r) {
			result = append(result, r)
		}
	}
	return result
}

// ToLabInventory converts a DeviceOpResult to a LabInventory item with the same content.
func (d *DeviceOpResult) ToLabInventory() (*apibq.LabInventory, error) {
	var dev *lab.ChromeOSDevice
	id := ""
	hostname := ""
	if d == nil {
		return nil, fmt.Errorf("deviceOpResult cannot be nil")
	}
	if d.Err != nil {
		return nil, fmt.Errorf("failed device response: %s", d.Err)
	}
	if d.Entity != nil {
		id = string(d.Entity.ID)
		hostname = d.Entity.Hostname
		if err := d.Entity.GetCrosDeviceProto(dev); err != nil {
			return nil, fmt.Errorf("get device proto: %s", err)
		}
	}
	utime, _ := ptypes.TimestampProto(d.Timestamp)
	return &apibq.LabInventory{
		Id:          id,
		Hostname:    hostname,
		Device:      dev,
		UpdatedTime: utime,
	}, nil
}

// Passed generates the list of devices passed the operation.
func (rs DeviceOpResults) Passed() []DeviceOpResult {
	return rs.filter(func(result *DeviceOpResult) bool {
		return result.Err == nil
	})
}

// Failed generates the list of devices failed the operation.
func (rs DeviceOpResults) Failed() []DeviceOpResult {
	return rs.filter(func(result *DeviceOpResult) bool {
		return result.Err != nil
	})
}
