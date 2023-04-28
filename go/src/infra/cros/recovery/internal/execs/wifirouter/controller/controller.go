// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package controller defines a common router controller class and
// implementations of this class per router device type.
package controller

import (
	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

func AnalyzeDeviceType(hostAccess tlw.Access) (ufspb.WifiRouter_APDeviceType, error) {
	//TODO implement me
	panic("implement me")
}

func NewController(deviceType ufspb.WifiRouter_APDeviceType, hostAccess tlw.Access) (APDeviceController, error) {
	switch deviceType {
	case ufspb.WifiRouter_AP_DEVICE_TYPE_CHROMEOS_GALE:
		return NewChromeOSGaleAPController(hostAccess)
	case ufspb.WifiRouter_AP_DEVICE_TYPE_OPENWRT:
		return NewOpenWrtAPController(hostAccess)
	case ufspb.WifiRouter_AP_DEVICE_TYPE_ASUSWRT:
		return NewAsusWrtAPController(hostAccess)
	}
	return nil, errors.Reason("unsupported APDeviceType %q", deviceType.String()).Err()
}

type APDeviceController interface {
	APDeviceType() ufspb.WifiRouter_APDeviceType
	Model() string
	Features() []ufspb.WifiRouter_APFeature
}
