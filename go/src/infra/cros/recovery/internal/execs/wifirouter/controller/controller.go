// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package controller defines a common router controller class and
// implementations of this class per router type.
package controller

import (
	"context"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/scopes"
	"infra/cros/recovery/tlw"
)

// AnalyzeDeviceType probes the AP host over ssh to determine its device type.
// TODO handle failures related to ASUSWRT ssh access
func AnalyzeDeviceType(ctx context.Context, log logger.Logger, hostAccess tlw.Access, resource string) (labapi.WifiRouterDeviceType, error) {
	if hostAccess == nil {
		return 0, errors.Reason("HostAccess must not be nil").Err()
	}

	// Check if it's a Gale device.
	deviceType := labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_CHROMEOS_GALE
	log.Infof("Checking if router host has the device type of %q", deviceType)
	host := newRouterHostAccess(log, hostAccess, resource, deviceType)
	if err := host.TrySsh(ctx); err != nil {
		log.Debugf("Failed to ssh into router host when treating it as the device type of %q: %v", deviceType, err)
	} else {
		isChromeOSGale, err := hostIsChromeOSGaleRouter(ctx, host)
		if err != nil {
			return 0, errors.Annotate(err, "failed to check if host has the device type %s", deviceType).Err()
		}
		if isChromeOSGale {
			return deviceType, nil
		}
	}

	// Check if it's an OpenWrt device.
	deviceType = labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT
	log.Infof("Checking if router host has the device type of %q", deviceType)
	host = newRouterHostAccess(log, hostAccess, resource, deviceType)
	if err := host.TrySsh(ctx); err != nil {
		log.Debugf("Failed to ssh into router host when treating it as the device type %q: %v", deviceType, err)
	} else {
		isOpenWrt, err := hostIsOpenWrtRouter(ctx, host)
		if err != nil {
			return 0, errors.Annotate(err, "failed to check if host has the device type of %s", deviceType).Err()
		}
		if isOpenWrt {
			return deviceType, nil
		}
	}

	// Check if it's an AsusWrt device.
	deviceType = labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_ASUSWRT
	log.Infof("Checking if router host has the device type of %q", deviceType)
	host = newRouterHostAccess(log, hostAccess, resource, deviceType)
	if err := host.TrySsh(ctx); err != nil {
		log.Debugf("Failed to ssh into router host when treating it as the device type %q: %v", deviceType, err)
	} else {
		isAsusWrt, err := hostIsAsusWrtRouter(ctx, host)
		if err != nil {
			return 0, errors.Annotate(err, "failed to check if host has the device type of %s", deviceType).Err()
		}
		if isAsusWrt {
			return deviceType, nil
		}
	}

	return labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_INVALID, nil
}

type APDeviceController interface {
	Log() logger.Logger
	WifiRouterHost() *tlw.WifiRouterHost
	DeviceType() labapi.WifiRouterDeviceType
	Model() (string, error)
	Features() ([]labapi.WifiRouterFeature, error)
	Reboot(ctx context.Context) error
}

func NewRouterDeviceController(ctx context.Context, log logger.Logger, hostAccess tlw.Access, resource string, wifiRouter *tlw.WifiRouterHost) (APDeviceController, error) {
	if hostAccess == nil {
		return nil, errors.Reason("HostAccess must not be nil").Err()
	}
	if wifiRouter == nil {
		return nil, errors.Reason("wifiRouter must not be nil").Err()
	}
	if wifiRouter.DeviceType == labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_UNKNOWN {
		return nil, errors.Reason("cannot control unknown router; it must be analyzed first").Err()
	}
	if wifiRouter.DeviceType == labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_INVALID {
		return nil, errors.Reason("cannot control invalid router").Err()
	}
	host := newRouterHostAccess(log, hostAccess, resource, wifiRouter.DeviceType)
	routerControllerStateKey := "wifirouter_controller_state/" + resource
	switch wifiRouter.DeviceType {
	case labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_CHROMEOS_GALE:
		return newChromeOSGaleRouterController(log, host, wifiRouter), nil
	case labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT:
		var controllerState *tlw.OpenWrtRouterControllerState
		if state, ok := scopes.ReadConfigParam(ctx, routerControllerStateKey); !ok {
			controllerState = &tlw.OpenWrtRouterControllerState{}
			scopes.PutConfigParam(ctx, routerControllerStateKey, controllerState)
		} else {
			controllerState, ok = state.(*tlw.OpenWrtRouterControllerState)
			if !ok {
				return nil, errors.Reason("stored controller state does not match device type %q: %v", wifiRouter.DeviceType.String(), state).Err()
			}
		}
		return newOpenWrtRouterController(log, host, wifiRouter, controllerState), nil
	case labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_ASUSWRT:
		var controllerState *tlw.AsusWrtRouterControllerState
		if state, ok := scopes.ReadConfigParam(ctx, routerControllerStateKey); !ok {
			controllerState = &tlw.AsusWrtRouterControllerState{}
			scopes.PutConfigParam(ctx, routerControllerStateKey, controllerState)
		} else {
			controllerState, ok = state.(*tlw.AsusWrtRouterControllerState)
			if !ok {
				return nil, errors.Reason("stored controller state does not match device type %q: %v", wifiRouter.DeviceType.String(), state).Err()
			}
		}
		return newAsusWrtRouterController(log, host, wifiRouter, controllerState), nil
	}
	return nil, errors.Reason("unsupported DeviceType %q", wifiRouter.DeviceType).Err()
}
