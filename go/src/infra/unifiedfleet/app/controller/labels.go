// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/cros/dutstate"
	"infra/libs/fleet/device/attacheddevice"
	"infra/libs/skylab/inventory/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/util"
)

func getMachineLSELabels(ctx context.Context, lse *ufspb.MachineLSE) (*ufspb.DeviceLabels, error) {
	// Get data based on device type
	if lse.GetChromeBrowserMachineLse() != nil {
		return getBrowserHostLabels(lse), nil
	} else if lse.GetChromeosMachineLse() != nil {
		return nil, errors.New("ChromeOS labels not implemented")
	} else if lse.GetAttachedDeviceLse() != nil {
		device, err := GetAttachedDeviceData(ctx, lse)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get attached device data").Err()
		}
		return getAttachedDeviceLabels(ctx, device), nil

	}
	// Ignore other LSEs (eg. labstation)
	return nil, nil
}

func getBrowserVMLabels(vm *ufspb.VM) *ufspb.DeviceLabels {
	state := dutstate.ConvertFromUFSState(vm.GetResourceState()).String()
	zone := vm.GetZone()
	return getBrowserLabelsResponse(vm.GetName(), state, zone)
}

func getBrowserHostLabels(lse *ufspb.MachineLSE) *ufspb.DeviceLabels {
	state := dutstate.ConvertFromUFSState(lse.GetResourceState()).String()
	zone := lse.GetZone()
	return getBrowserLabelsResponse(lse.GetName(), state, zone)
}

func getBrowserLabelsResponse(hostname, state, zone string) *ufspb.DeviceLabels {
	return &ufspb.DeviceLabels{
		Hostname: hostname,
		Labels: map[string]*ufspb.SchedulableLabelValues{
			"ufs_state": {LabelValues: []string{state}},
			// Duplicate state to dut_state to reuse analytics logic built for ChromeOS lab
			"dut_state": {LabelValues: []string{state}},
			"ufs_zone":  {LabelValues: []string{zone}},
		},
	}
}

func getAttachedDeviceLabels(ctx context.Context, deviceData *ufsAPI.AttachedDeviceData) *ufspb.DeviceLabels {
	dims := getAttachedDeviceSwarmingDimensions(ctx, deviceData)
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = deviceData.GetLabConfig().GetName()
	// botstate labels from shivas internal-print-bot-info
	deviceLabels.Labels["lab_config_version_index"] = &ufspb.SchedulableLabelValues{LabelValues: []string{deviceData.GetLabConfig().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_version_index"] = &ufspb.SchedulableLabelValues{LabelValues: []string{deviceData.GetDutState().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	return deviceLabels
}

func getAttachedDeviceSwarmingDimensions(ctx context.Context, deviceData *ufsAPI.AttachedDeviceData) *swarming.Dimensions {
	r := func(e error) {
		logging.Warningf(ctx, "Problem getting device data for AttachedDevice %s: %s", deviceData.GetLabConfig().GetName(), e.Error())
	}
	dutState := dutstate.Info{
		State:    dutstate.ConvertFromUFSState(deviceData.GetLabConfig().GetResourceState()),
		Time:     deviceData.GetLabConfig().GetUpdateTime().GetSeconds(),
		DeviceId: deviceData.GetLabConfig().GetMachines()[0],
	}
	dims := attacheddevice.GetAttachedDeviceBotDims(ctx, r, dutState, deviceData)
	return &dims
}

func convertSwarmingDimensionsToDeviceLabels(dims *swarming.Dimensions) *ufspb.DeviceLabels {
	deviceLabels := &ufspb.DeviceLabels{
		Hostname: "",
		Labels:   make(map[string]*ufspb.SchedulableLabelValues),
	}
	for k, v := range *dims {
		deviceLabels.Labels[k] = &ufspb.SchedulableLabelValues{LabelValues: v}
	}
	return deviceLabels

}
