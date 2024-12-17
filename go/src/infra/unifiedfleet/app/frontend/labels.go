// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	grpcStatus "google.golang.org/grpc/status"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

	"infra/cros/dutstate"
	"infra/libs/fleet/device/attacheddevice"
	"infra/libs/fleet/device/dut"
	"infra/libs/fleet/device/schedulingunit"
	"infra/libs/skylab/inventory/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"infra/unifiedfleet/app/controller"
	"infra/unifiedfleet/app/util"
)

func (*FleetServerImpl) GetDeviceLabels(ctx context.Context, req *ufsAPI.GetDeviceLabelsRequest) (rsp *ufsAPI.GetDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	// Find LSE for hostname/asset tag
	req.Hostname = util.RemovePrefix(req.GetHostname())
	ns := util.GetNamespaceFromCtx(ctx)
	logging.Infof(ctx, "querying namespace %q", ns)
	if ns == util.BrowserNamespace {
		return getChromeBrowserLabels(ctx, req.Hostname)
	} else {
		return getChromeOSLabels(ctx, req.Hostname)
	}
}

func (*FleetServerImpl) ListDeviceLabels(ctx context.Context, req *ufsAPI.ListDeviceLabelsRequest) (rsp *ufsAPI.ListDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()
	return nil, errors.New("ListDeviceLabels not implemented")
}

func getChromeBrowserLabels(ctx context.Context, hostname string) (rsp *ufsAPI.GetDeviceLabelsResponse, err error) {
	lse, err := controller.GetMachineLSE(ctx, hostname)
	if err != nil {
		vm, err := controller.GetVM(ctx, hostname)
		if err != nil {
			return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
		}
		if vm == nil {
			return nil, fmt.Errorf("failed to get vm for %s", hostname)
		}
		return getBrowserVMLabels(vm), nil
	}

	// Get data based on device type
	if lse.GetChromeBrowserMachineLse() != nil {
		return getBrowserHostLabels(lse), nil
	} else if lse.GetAttachedDeviceLse() != nil {
		device, err := controller.GetAttachedDeviceData(ctx, lse)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get attached device data").Err()
		}
		dims := getAttachedDeviceSwarmingDimensions(ctx, device)
		return getAttachedDeviceLabels(ctx, device, dims), nil

	}
	return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
}

func getBrowserVMLabels(vm *ufspb.VM) *ufsAPI.GetDeviceLabelsResponse {
	state := dutstate.ConvertFromUFSState(vm.GetResourceState()).String()
	zone := vm.GetZone()
	return getBrowserLabelsResponse(vm.GetName(), state, zone)
}

func getBrowserHostLabels(lse *ufspb.MachineLSE) *ufsAPI.GetDeviceLabelsResponse {
	state := dutstate.ConvertFromUFSState(lse.GetResourceState()).String()
	zone := lse.GetZone()
	return getBrowserLabelsResponse(lse.GetName(), state, zone)
}

func getBrowserLabelsResponse(hostname, state, zone string) *ufsAPI.GetDeviceLabelsResponse {
	return &ufsAPI.GetDeviceLabelsResponse{
		DeviceLabels: &ufsAPI.DeviceLabels{
			Hostname: hostname,
			Labels: map[string]*ufsAPI.LabelValues{
				"ufs_state": &ufsAPI.LabelValues{Value: []string{state}},
				// Duplicate state to dut_state to reuse analytics logic built for ChromeOS lab
				"dut_state": &ufsAPI.LabelValues{Value: []string{state}},
				"ufs_zone":  &ufsAPI.LabelValues{Value: []string{zone}},
			},
		},
	}
}

func getChromeOSLabels(ctx context.Context, hostname string) (rsp *ufsAPI.GetDeviceLabelsResponse, err error) {
	lse, err := controller.GetMachineLSE(ctx, hostname)
	if err != nil {
		// Try to query and return SchedulingUnit if failed to fetch lse
		su, err := controller.GetSchedulingUnit(ctx, hostname)
		if err != nil {
			return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
		}
		if su == nil {
			return nil, fmt.Errorf("failed to get scheduling unit for %s", hostname)
		}
		dims, err := getSchedulingUnitSwarmingDimensions(ctx, su)
		if err != nil {
			return nil, err
		}
		return getSchedulingUnitLabels(ctx, su, dims), nil
	}

	// Get data based on device type
	if lse.GetChromeosMachineLse() != nil {
		device, err := controller.GetChromeOSDeviceData(ctx, "", hostname)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get chromeos device data").Err()
		}
		dims := getChromeOSBotSwarmingDimensions(ctx, device)
		return getChromeOSBotLabels(ctx, device, dims), nil
	} else if lse.GetAttachedDeviceLse() != nil {
		device, err := controller.GetAttachedDeviceData(ctx, lse)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get attached device data").Err()
		}
		dims := getAttachedDeviceSwarmingDimensions(ctx, device)
		return getAttachedDeviceLabels(ctx, device, dims), nil
	}
	return nil, grpcStatus.Error(codes.NotFound, "no valid device found")
}

func getSchedulingUnitSwarmingDimensions(ctx context.Context, su *ufspb.SchedulingUnit) (*swarming.Dimensions, error) {
	var dutsDims []swarming.Dimensions
	var botDimensions swarming.Dimensions
	for _, hostname := range su.GetMachineLSEs() {
		lse, err := controller.GetMachineLSE(ctx, hostname)
		if err != nil {
			return nil, err
		}

		// Get data based on device type
		if lse.GetChromeosMachineLse() != nil {
			device, err := controller.GetChromeOSDeviceData(ctx, "", hostname)
			if err != nil {
				return nil, errors.Annotate(err, "getSchedulingUnitSwarmingDimensions: failed to get chromeos device data").Err()
			}
			botDimensions = *getChromeOSBotSwarmingDimensions(ctx, device)
		} else if lse.GetAttachedDeviceLse() != nil {
			device, err := controller.GetAttachedDeviceData(ctx, lse)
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

func getSchedulingUnitLabels(ctx context.Context, su *ufspb.SchedulingUnit, dims *swarming.Dimensions) *ufsAPI.GetDeviceLabelsResponse {
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = su.GetName()
	deviceLabels.Labels["scheduling_unit_version_index"] = &ufsAPI.LabelValues{Value: []string{su.GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	return &ufsAPI.GetDeviceLabelsResponse{DeviceLabels: deviceLabels}
}

func getChromeOSBotSwarmingDimensions(ctx context.Context, deviceData *ufspb.ChromeOSDeviceData) *swarming.Dimensions {
	r := func(e error) { /* nothing */ }
	dutState := dutstate.Info{
		State:    dutstate.ConvertFromUFSState(deviceData.GetLabConfig().GetResourceState()),
		Time:     deviceData.GetLabConfig().GetUpdateTime().Seconds,
		DeviceId: deviceData.GetLabConfig().GetMachines()[0],
	}
	dims := dut.GetDUTBotDims(ctx, r, dutState, deviceData)
	return &dims
}

func getChromeOSBotLabels(ctx context.Context, deviceData *ufspb.ChromeOSDeviceData, dims *swarming.Dimensions) *ufsAPI.GetDeviceLabelsResponse {
	d := deviceData.GetDutV1()
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = deviceData.GetLabConfig().GetName()
	for _, kv := range d.GetCommon().GetAttributes() {
		k, v := kv.GetKey(), kv.GetValue()
		appendLabelValues(deviceLabels, k, v)
	}

	deviceLabels.Labels["storage_state"] = &ufsAPI.LabelValues{Value: []string{d.GetCommon().GetLabels().GetPeripherals().GetStorageState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["servo_usb_state"] = &ufsAPI.LabelValues{Value: []string{d.GetCommon().GetLabels().GetPeripherals().GetServoUsbState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["battery_state"] = &ufsAPI.LabelValues{Value: []string{d.GetCommon().GetLabels().GetPeripherals().GetBatteryState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["wifi_state"] = &ufsAPI.LabelValues{Value: []string{d.GetCommon().GetLabels().GetPeripherals().GetWifiState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["bluetooth_state"] = &ufsAPI.LabelValues{Value: []string{d.GetCommon().GetLabels().GetPeripherals().GetBluetoothState().String()[len("HARDWARE_"):]}}
	deviceLabels.Labels["rpm_state"] = &ufsAPI.LabelValues{Value: []string{d.GetCommon().GetLabels().GetPeripherals().GetRpmState().String()}}
	deviceLabels.Labels["lab_config_version_index"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetLabConfig().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_version_index"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetDutState().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_reason"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetDutState().GetDutStateReason()}}

	return &ufsAPI.GetDeviceLabelsResponse{DeviceLabels: deviceLabels}
}

func getAttachedDeviceSwarmingDimensions(ctx context.Context, deviceData *ufsAPI.AttachedDeviceData) *swarming.Dimensions {
	r := func(e error) { /* nothing */ }
	dutState := dutstate.Info{
		State:    dutstate.ConvertFromUFSState(deviceData.GetLabConfig().GetResourceState()),
		Time:     deviceData.GetLabConfig().GetUpdateTime().Seconds,
		DeviceId: deviceData.GetLabConfig().GetMachines()[0],
	}
	dims := attacheddevice.GetAttachedDeviceBotDims(ctx, r, dutState, deviceData)
	return &dims
}

func getAttachedDeviceLabels(ctx context.Context, deviceData *ufsAPI.AttachedDeviceData, dims *swarming.Dimensions) *ufsAPI.GetDeviceLabelsResponse {
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = deviceData.GetLabConfig().GetName()
	deviceLabels.Labels["lab_config_version_index"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetLabConfig().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_version_index"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetDutState().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	return &ufsAPI.GetDeviceLabelsResponse{DeviceLabels: deviceLabels}
}

func appendLabelValues(labels *ufsAPI.DeviceLabels, k string, v string) {
	if _, ok := labels.Labels[k]; !ok {
		labels.Labels[k] = &ufsAPI.LabelValues{Value: []string{}}
	}
	labels.Labels[k].Value = append(labels.Labels[k].Value, v)
}

func convertSwarmingDimensionsToDeviceLabels(dims *swarming.Dimensions) *ufsAPI.DeviceLabels {
	deviceLabels := &ufsAPI.DeviceLabels{
		Hostname: "",
		Labels:   make(map[string]*ufsAPI.LabelValues),
	}
	for k, v := range *dims {
		deviceLabels.Labels[k] = &ufsAPI.LabelValues{Value: v}
	}
	return deviceLabels

}
