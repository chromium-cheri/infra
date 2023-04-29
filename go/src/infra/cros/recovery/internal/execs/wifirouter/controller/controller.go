// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package controller defines a common router controller class and
// implementations of this class per router device type.
package controller

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

func AnalyzeDeviceType(ctx context.Context, hostAccess tlw.Access) (ufspb.WifiRouter_APDeviceType, error) {
	isChromeOSGale, err := hostIsChromeOSGaleAP(ctx, hostAccess)
	if err != nil {
		return 0, errors.Annotate(err, "failed to check if host has the device type of %s", ufspb.WifiRouter_AP_DEVICE_TYPE_CHROMEOS_GALE).Err()
	}
	if isChromeOSGale {
		return ufspb.WifiRouter_AP_DEVICE_TYPE_CHROMEOS_GALE, nil
	}

	isOpenWrt, err := hostIsOpenWrtAP(ctx, hostAccess)
	if err != nil {
		return 0, errors.Annotate(err, "failed to check if host has the device type of %s", ufspb.WifiRouter_AP_DEVICE_TYPE_OPENWRT).Err()
	}
	if isOpenWrt {
		return ufspb.WifiRouter_AP_DEVICE_TYPE_OPENWRT, nil
	}

	isAsusWrt, err := hostIsAsusWrtAP(ctx, hostAccess)
	if err != nil {
		return 0, errors.Annotate(err, "failed to check if host has the device type of %s", ufspb.WifiRouter_AP_DEVICE_TYPE_ASUSWRT).Err()
	}
	if isAsusWrt {
		return ufspb.WifiRouter_AP_DEVICE_TYPE_ASUSWRT, nil
	}

	return ufspb.WifiRouter_AP_DEVICE_TYPE_INVALID, nil
}

func NewController(ctx context.Context, deviceType ufspb.WifiRouter_APDeviceType, hostAccess tlw.Access) (APDeviceController, error) {
	switch deviceType {
	case ufspb.WifiRouter_AP_DEVICE_TYPE_CHROMEOS_GALE:
		return NewChromeOSGaleAPController(hostAccess)
	case ufspb.WifiRouter_AP_DEVICE_TYPE_OPENWRT:
		return NewOpenWrtAPController(ctx, hostAccess)
	case ufspb.WifiRouter_AP_DEVICE_TYPE_ASUSWRT:
		return NewAsusWrtAPController(ctx, hostAccess)
	}
	return nil, errors.Reason("unsupported APDeviceType %q", deviceType.String()).Err()
}

type APDeviceController interface {
	APDeviceType() ufspb.WifiRouter_APDeviceType
	Model() string
	Features() []ufspb.WifiRouter_APFeature
}
