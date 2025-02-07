// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//lint:ignore ST1003 Allows for fields named Id instead of ID, this is dont to stay in sync with the proto filespackage database
package database

import (
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
)

// DeviceDAO rappresents a device as saved in AlloyDB
type DeviceDAO struct {
	Id           string
	DutId        string
	Address      *DeviceAddressDAO
	Type         string
	State        string
	HardwareReqs *HardwareRequirementsDAO
}

type DeviceAddressDAO struct {
	Host string
	Port int32
}

type HardwareRequirementsDAO struct {
	SchedulableLabels map[string]*HardwareRequirements_LabelValues
}

type HardwareRequirements_LabelValues struct {
	Values []string
}

func FromDeviceMangerDevice(device *api.Device) *DeviceDAO {
	hardwareReqs := &HardwareRequirementsDAO{
		SchedulableLabels: map[string]*HardwareRequirements_LabelValues{},
	}
	for k, v := range device.HardwareReqs.SchedulableLabels {
		hardwareReqs.SchedulableLabels[k] = &HardwareRequirements_LabelValues{
			Values: v.Values,
		}
	}

	return &DeviceDAO{
		Id:    device.Id,
		DutId: device.DutId,
		Address: &DeviceAddressDAO{
			Host: device.Address.Host,
			Port: device.Address.Port,
		},
		Type:         device.Type.String(),
		State:        device.State.String(),
		HardwareReqs: hardwareReqs,
	}
}

func (device *DeviceDAO) DeviceAsDBArguments() []any {
	var port string
	if device.Address != nil {
		port = fmt.Sprintf("%d", device.Address.Port)
	} else {
		port = ""
	}

	return []any{
		device.Id,
		device.DutId,
		device.Address.Host,
		port,
		device.Type,
		device.State,
		device.HardwareReqs.SchedulableLabels,
	}

}
