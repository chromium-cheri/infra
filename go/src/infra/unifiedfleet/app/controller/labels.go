// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/cros/dutstate"
	"infra/libs/fleet/device/attacheddevice"
	"infra/libs/fleet/device/dut"
	"infra/libs/fleet/device/schedulingunit"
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
		device, err := GetChromeOSDeviceDataWithLSEAndMachine(ctx, lse, nil)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get chromeos device data").Err()
		}
		return getChromeOSBotLabels(ctx, device), nil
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

func getChromeOSBotLabelsWithLSEAndMachine(ctx context.Context, lse *ufspb.MachineLSE, machine *ufspb.Machine) (*ufspb.DeviceLabels, error) {
	if lse.GetChromeosMachineLse() == nil {
		// Ignore other LSEs (eg. labstation)
		return nil, nil
	}

	deviceData, err := GetChromeOSDeviceDataWithLSEAndMachine(ctx, lse, machine)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get chromeos device data").Err()
	}
	return getChromeOSBotLabels(ctx, deviceData), nil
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

func getSchedulingUnitLabels(ctx context.Context, su *ufspb.SchedulingUnit) (*ufspb.DeviceLabels, error) {
	dims, err := getSchedulingUnitSwarmingDimensions(ctx, su)
	if err != nil {
		return nil, err
	}
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = su.GetName()
	// botstate labels from library
	dutstate := schedulingunit.GetSchedulingUnitBotState(su)
	for k, v := range dutstate {
		deviceLabels.Labels[k] = &ufspb.SchedulableLabelValues{LabelValues: v}
	}
	return deviceLabels, nil
}

func getSchedulingUnitSwarmingDimensions(ctx context.Context, su *ufspb.SchedulingUnit) (*swarming.Dimensions, error) {
	var dutsDims []swarming.Dimensions
	var botDimensions swarming.Dimensions
	for _, hostname := range su.GetMachineLSEs() {
		lse, err := GetMachineLSE(ctx, hostname)
		if err != nil {
			return nil, err
		}

		// Get data based on device type
		if lse.GetChromeosMachineLse() != nil {
			device, err := GetChromeOSDeviceData(ctx, "", hostname)
			if err != nil {
				return nil, errors.Annotate(err, "getSchedulingUnitSwarmingDimensions: failed to get chromeos device data").Err()
			}
			botDimensions = *getChromeOSBotSwarmingDimensions(ctx, device)
		} else if lse.GetAttachedDeviceLse() != nil {
			device, err := GetAttachedDeviceData(ctx, lse)
			if err != nil {
				return nil, errors.Annotate(err, "getSchedulingUnitSwarmingDimensions: failed to get attached device data").Err()
			}
			botDimensions = *getAttachedDeviceSwarmingDimensions(ctx, device)
		} else {
			return nil, fmt.Errorf("getSchedulingUnitSwarmingDimensions: SchedulingUnit %s MachineLSE %s not recognized", su.GetName(), hostname)
		}
		dutsDims = append(dutsDims, botDimensions)
	}
	dims := swarming.Dimensions(schedulingunit.GetSchedulingUnitDimensions(su, dutsDims))
	return &dims, nil
}

func getChromeOSBotLabels(ctx context.Context, deviceData *ufspb.ChromeOSDeviceData) *ufspb.DeviceLabels {
	dims := getChromeOSBotSwarmingDimensions(ctx, deviceData)
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = deviceData.GetLabConfig().GetName()

	// botstate labels from shivas internal-print-bot-info
	d := deviceData.GetDutV1()
	for _, kv := range d.GetCommon().GetAttributes() {
		k, v := kv.GetKey(), kv.GetValue()
		appendLabelValues(deviceLabels, k, v)
	}
	deviceLabels.Labels["storage_state"] = &ufspb.SchedulableLabelValues{LabelValues: []string{d.GetCommon().GetLabels().GetPeripherals().GetStorageState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["servo_usb_state"] = &ufspb.SchedulableLabelValues{LabelValues: []string{d.GetCommon().GetLabels().GetPeripherals().GetServoUsbState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["battery_state"] = &ufspb.SchedulableLabelValues{LabelValues: []string{d.GetCommon().GetLabels().GetPeripherals().GetBatteryState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["wifi_state"] = &ufspb.SchedulableLabelValues{LabelValues: []string{d.GetCommon().GetLabels().GetPeripherals().GetWifiState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["bluetooth_state"] = &ufspb.SchedulableLabelValues{LabelValues: []string{d.GetCommon().GetLabels().GetPeripherals().GetBluetoothState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["rpm_state"] = &ufspb.SchedulableLabelValues{LabelValues: []string{d.GetCommon().GetLabels().GetPeripherals().GetRpmState().String()}}
	deviceLabels.Labels["lab_config_version_index"] = &ufspb.SchedulableLabelValues{LabelValues: []string{deviceData.GetLabConfig().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_version_index"] = &ufspb.SchedulableLabelValues{LabelValues: []string{deviceData.GetDutState().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_reason"] = &ufspb.SchedulableLabelValues{LabelValues: []string{deviceData.GetDutState().GetDutStateReason()}}
	return deviceLabels
}

func getChromeOSBotSwarmingDimensions(ctx context.Context, deviceData *ufspb.ChromeOSDeviceData) *swarming.Dimensions {
	r := func(e error) {
		logging.Warningf(ctx, "Problem getting device data for DUT %s: %s", deviceData.GetLabConfig().GetName(), e.Error())
	}
	dutState := dutstate.Info{
		State:    dutstate.ConvertFromUFSState(deviceData.GetLabConfig().GetResourceState()),
		Time:     deviceData.GetLabConfig().GetUpdateTime().GetSeconds(),
		DeviceId: deviceData.GetLabConfig().GetMachines()[0],
	}
	dims := dut.GetDUTBotDims(ctx, r, dutState, deviceData)
	return &dims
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
		Time:     deviceData.GetLabConfig().GetUpdateTime().Seconds,
		DeviceId: deviceData.GetLabConfig().GetMachines()[0],
	}
	dims := attacheddevice.GetAttachedDeviceBotDims(ctx, r, dutState, deviceData)
	return &dims
}

func appendLabelValues(labels *ufspb.DeviceLabels, k string, v string) {
	if _, ok := labels.Labels[k]; !ok {
		labels.Labels[k] = &ufspb.SchedulableLabelValues{LabelValues: []string{}}
	}
	labels.Labels[k].LabelValues = append(labels.Labels[k].LabelValues, v)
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
