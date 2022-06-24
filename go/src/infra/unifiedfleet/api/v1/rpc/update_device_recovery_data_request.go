// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This file enriches UpdateDeviceRecoveryDataRequest to maintains backward and
// forward compatibility to support the legacy and new message format.
// TODO(b/236170648): Remove this file after integration of Android devices
// with PARIS is completed.

package ufspb

import (
	"go.chromium.org/chromiumos/config/go/test/lab/api"

	lab "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

type DutRecoveryDataInterface interface {
	GetSerialNumber() string
	GetHwID() string
	GetDeviceSku() string
}

type PeripheralInterface interface {
	GetHostname() string
	GetState() lab.PeripheralState
}

type LabDataInterface interface {
	GetServoType() string
	GetServoTopology() *lab.ServoTopology
	GetServoUsbDrive() *api.UsbDrive
	GetSmartUsbhub() bool
	GetWifiRoutersInterface() []PeripheralInterface
	GetBluetoothPeersInterface() []PeripheralInterface
}

func (x *UpdateDeviceRecoveryDataRequest) GetDutId() string {
	dutId := x.GetDeviceId()
	if dutId == "" {
		return x.GetChromeosDeviceId()
	}
	return dutId
}

func (x *UpdateDeviceRecoveryDataRequest) GetChromeOsDutState() *lab.DutState {
	switch x.GetResourceType() {
	case UpdateDeviceRecoveryDataRequest_RESOURCE_TYPE_CHROMEOS_DEVICE:
		return x.GetChromeos().GetDutState()
	case UpdateDeviceRecoveryDataRequest_RESOURCE_TYPE_UNSPECIFIED:
		// Legacy case
		return x.GetDutState()
	}
	return nil
}

func (x *UpdateDeviceRecoveryDataRequest) GetDutRecoveryDataInterface() DutRecoveryDataInterface {
	switch x.GetResourceType() {
	case UpdateDeviceRecoveryDataRequest_RESOURCE_TYPE_CHROMEOS_DEVICE:
		return x.GetChromeos().GetDutData()
	case UpdateDeviceRecoveryDataRequest_RESOURCE_TYPE_UNSPECIFIED:
		// Legacy case
		return x.GetDutData()
	}
	return nil
}

func (x *UpdateDeviceRecoveryDataRequest) GetLabDataInterface() LabDataInterface {
	switch x.GetResourceType() {
	case UpdateDeviceRecoveryDataRequest_RESOURCE_TYPE_CHROMEOS_DEVICE:
		return x.GetChromeos().GetLabData()
	case UpdateDeviceRecoveryDataRequest_RESOURCE_TYPE_UNSPECIFIED:
		// Legacy case
		return x.GetLabData()
	}
	return nil
}

func (x *ChromeOsRecoveryData_LabData) GetWifiRoutersInterface() []PeripheralInterface {
	s := make([]PeripheralInterface, len(x.GetWifiRouters()))
	for i, v := range x.GetWifiRouters() {
		s[i] = v
	}
	return s
}

func (x *UpdateDeviceRecoveryDataRequest_LabData) GetWifiRoutersInterface() []PeripheralInterface {
	s := make([]PeripheralInterface, len(x.GetWifiRouters()))
	for i, v := range x.GetWifiRouters() {
		s[i] = v
	}
	return s
}

func (x *ChromeOsRecoveryData_LabData) GetBluetoothPeersInterface() []PeripheralInterface {
	s := make([]PeripheralInterface, len(x.GetBluetoothPeers()))
	for i, v := range x.GetBluetoothPeers() {
		s[i] = v
	}
	return s
}

func (x *UpdateDeviceRecoveryDataRequest_LabData) GetBluetoothPeersInterface() []PeripheralInterface {
	s := make([]PeripheralInterface, len(x.GetBlueoothPeers()))
	for i, v := range x.GetBlueoothPeers() {
		s[i] = v
	}
	return s
}
