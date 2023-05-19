// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package controller defines a common router controller class and
// implementations of this class per router device type.
package controller

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/tlw"
)

// AnalyzeDeviceType probes the AP host over ssh to determine its device type.
// TODO handle failures related to ASUSWRT ssh access
func AnalyzeDeviceType(ctx context.Context, log logger.Logger, hostAccess tlw.Access, resource string) (tlw.APDeviceType, error) {
	if hostAccess == nil {
		return 0, errors.Reason("HostAccess must not be nil").Err()
	}

	host := newApHostAccess(log, hostAccess, resource, tlw.APDeviceType_AP_DEVICE_TYPE_CHROMEOS_GALE)
	isChromeOSGale, err := hostIsChromeOSGaleAP(ctx, host)
	if err != nil {
		return 0, errors.Annotate(err, "failed to check if host has the device type of %s", tlw.APDeviceType_AP_DEVICE_TYPE_CHROMEOS_GALE).Err()
	}
	if isChromeOSGale {
		return tlw.APDeviceType_AP_DEVICE_TYPE_CHROMEOS_GALE, nil
	}

	host = newApHostAccess(log, hostAccess, resource, tlw.APDeviceType_AP_DEVICE_TYPE_OPENWRT)
	isOpenWrt, err := hostIsOpenWrtAP(ctx, host)
	if err != nil {
		return 0, errors.Annotate(err, "failed to check if host has the device type of %s", tlw.APDeviceType_AP_DEVICE_TYPE_OPENWRT).Err()
	}
	if isOpenWrt {
		return tlw.APDeviceType_AP_DEVICE_TYPE_OPENWRT, nil
	}

	host = newApHostAccess(log, hostAccess, resource, tlw.APDeviceType_AP_DEVICE_TYPE_ASUSWRT)
	isAsusWrt, err := hostIsAsusWrtAP(ctx, host)
	if err != nil {
		return 0, errors.Annotate(err, "failed to check if host has the device type of %s", tlw.APDeviceType_AP_DEVICE_TYPE_ASUSWRT).Err()
	}
	if isAsusWrt {
		return tlw.APDeviceType_AP_DEVICE_TYPE_ASUSWRT, nil
	}

	return tlw.APDeviceType_AP_DEVICE_TYPE_INVALID, nil
}

func NewAPDeviceController(log logger.Logger, hostAccess tlw.Access, resource string, wifiRouter *tlw.WifiRouterHost) (APDeviceController, error) {
	if hostAccess == nil {
		return nil, errors.Reason("HostAccess must not be nil").Err()
	}
	if wifiRouter == nil {
		return nil, errors.Reason("wifiRouter must not be nil").Err()
	}
	if wifiRouter.DeviceType == tlw.APDeviceType_AP_DEVICE_TYPE_UNKNOWN {
		return nil, errors.Reason("cannot control unknown AP device; it must be analyzed first").Err()
	}
	if wifiRouter.DeviceType == tlw.APDeviceType_AP_DEVICE_TYPE_INVALID {
		return nil, errors.Reason("cannot control invalid AP device").Err()
	}
	host := newApHostAccess(log, hostAccess, resource, wifiRouter.DeviceType)
	switch wifiRouter.DeviceType {
	case tlw.APDeviceType_AP_DEVICE_TYPE_CHROMEOS_GALE:
		return newChromeOSGaleAPController(log, host, wifiRouter), nil
	case tlw.APDeviceType_AP_DEVICE_TYPE_OPENWRT:
		controllerState := wifiRouter.GetOpenwrtApControllerState()
		if controllerState == nil {
			if wifiRouter.ApControllerState != nil {
				return nil, errors.Reason("stored controller state does not match device type %q", wifiRouter.DeviceType.String()).Err()
			}
			controllerState = &tlw.OpenWrtAPControllerState{}
			wifiRouter.ApControllerState = &tlw.WifiRouterHost_OpenwrtApControllerState{
				OpenwrtApControllerState: controllerState,
			}
		}
		return newOpenWrtAPController(log, host, wifiRouter, controllerState), nil
	case tlw.APDeviceType_AP_DEVICE_TYPE_ASUSWRT:
		controllerState := wifiRouter.GetAsuswrtApControllerState()
		if controllerState == nil {
			if wifiRouter.ApControllerState != nil {
				return nil, errors.Reason("stored controller state does not match device type %q", wifiRouter.DeviceType.String()).Err()
			}
			controllerState = &tlw.AsusWrtAPControllerState{}
			wifiRouter.ApControllerState = &tlw.WifiRouterHost_AsuswrtApControllerState{
				AsuswrtApControllerState: controllerState,
			}
		}
		return newAsusWrtAPController(log, host, wifiRouter, controllerState), nil
	}
	return nil, errors.Reason("unsupported APDeviceType %q", wifiRouter.DeviceType).Err()
}

type APDeviceController interface {
	Log() logger.Logger
	WifiRouterHost() *tlw.WifiRouterHost
	APDeviceType() tlw.APDeviceType
	Model() (string, error)
	Features() ([]tlw.APFeature, error)
	Reboot(ctx context.Context) error
}
