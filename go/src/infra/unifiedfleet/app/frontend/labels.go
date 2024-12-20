// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	grpcStatus "google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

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

	req.Hostname = util.RemovePrefix(req.GetHostname())
	ns := util.GetNamespaceFromCtx(ctx)
	logging.Infof(ctx, "querying namespace %q", ns)
	var labels *ufsAPI.DeviceLabels
	if ns == util.BrowserNamespace {
		labels, err = getChromeBrowserLabels(ctx, req.Hostname)
	} else {
		labels, err = getChromeOSLabels(ctx, req.Hostname)
	}
	if err != nil {
		return nil, err
	}
	return &ufsAPI.GetDeviceLabelsResponse{DeviceLabels: labels}, nil
}

func (*FleetServerImpl) ListDeviceLabels(ctx context.Context, req *ufsAPI.ListDeviceLabelsRequest) (rsp *ufsAPI.ListDeviceLabelsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	ns := util.GetNamespaceFromCtx(ctx)
	logging.Infof(ctx, "querying namespace %q", ns)
	var labelsList []*ufsAPI.DeviceLabels
	if ns == util.BrowserNamespace {
		labelsList, err = listChromeBrowserLabels(ctx)
	} else {
		labelsList, err = listChromeOSLabels(ctx)
	}
	if err != nil {
		return nil, err
	}
	return &ufsAPI.ListDeviceLabelsResponse{DevicesLabels: labelsList}, nil
}

func listChromeBrowserLabels(ctx context.Context) (devicesLabels []*ufsAPI.DeviceLabels, err error) {
	lsesLabels, err := listLabelsRoutine(
		ctx,
		func(ctx context.Context, pageToken string) ([]proto.Message, string, error) {
			lses, pageToken, err := controller.ListMachineLSEs(ctx, util.MaxPageSize, pageToken, "", false, false)
			pms := make([]proto.Message, len(lses))
			for i, lse := range lses {
				pms[i] = lse
			}
			return pms, pageToken, err
		},
		func(ctx context.Context, pm proto.Message) (*ufsAPI.DeviceLabels, error) {
			lse := pm.(*ufspb.MachineLSE)
			return getMachineLSELabels(ctx, lse)
		},
	)
	if err != nil {
		return nil, err
	}
	vmsLabels, err := listLabelsRoutine(
		ctx,
		func(ctx context.Context, pageToken string) ([]proto.Message, string, error) {
			vms, pageToken, err := controller.ListVMs(ctx, util.MaxPageSize, pageToken, "", false)
			pms := make([]proto.Message, len(vms))
			for i, vm := range vms {
				pms[i] = vm
			}
			return pms, pageToken, err
		},
		func(ctx context.Context, pm proto.Message) (*ufsAPI.DeviceLabels, error) {
			vm := pm.(*ufspb.VM)
			return getBrowserVMLabels(vm), nil
		},
	)
	if err != nil {
		return nil, err
	}
	return append(lsesLabels, vmsLabels...), nil
}

func listChromeOSLabels(ctx context.Context) (devicesLabels []*ufsAPI.DeviceLabels, err error) {
	lsesLabels, err := listLabelsRoutine(
		ctx,
		func(ctx context.Context, pageToken string) ([]proto.Message, string, error) {
			lses, pageToken, err := controller.ListMachineLSEs(ctx, util.MaxPageSize, pageToken, "", false, false)
			pms := make([]proto.Message, len(lses))
			for i, lse := range lses {
				pms[i] = lse
			}
			return pms, pageToken, err
		},
		func(ctx context.Context, pm proto.Message) (*ufsAPI.DeviceLabels, error) {
			lse := pm.(*ufspb.MachineLSE)
			return getMachineLSELabels(ctx, lse)
		},
	)
	if err != nil {
		return nil, err
	}
	susLabels, err := listLabelsRoutine(
		ctx,
		func(ctx context.Context, pageToken string) ([]proto.Message, string, error) {
			sus, pageToken, err := controller.ListSchedulingUnits(ctx, util.MaxPageSize, pageToken, "", false)
			pms := make([]proto.Message, len(sus))
			for i, su := range sus {
				pms[i] = su
			}
			return pms, pageToken, err
		},
		func(ctx context.Context, pm proto.Message) (*ufsAPI.DeviceLabels, error) {
			su := pm.(*ufspb.SchedulingUnit)
			return getSchedulingUnitLabels(ctx, su)
		},
	)
	if err != nil {
		return nil, err
	}
	return append(lsesLabels, susLabels...), nil
}

type token struct{}
type listControllerFunc func(ctx context.Context, pageToken string) ([]proto.Message, string, error)
type getLabelsFunc func(ctx context.Context, pm proto.Message) (*ufsAPI.DeviceLabels, error)

// Limit number of go routines
const (
	workerLimit = 100
)

func listLabelsRoutine(ctx context.Context, listController listControllerFunc, getLabels getLabelsFunc) (devicesLabels []*ufsAPI.DeviceLabels, err error) {
	// DeviceLabel queue
	queue := make(chan *ufsAPI.DeviceLabels, util.MaxPageSize)
	// worker limits with semaphore via buffered channel
	sem := make(chan token, workerLimit)
	defer close(sem)

	go func() {
		var pms []proto.Message
		var pageToken string
		for {
			//pms, pageToken, err = controller.ListMachineLSEs(ctx, util.MaxPageSize, pageToken, "", false, false)
			pms, pageToken, err = listController(ctx, pageToken)
			if err != nil {
				break
			}
			for _, pm := range pms {
				// blocks once we hit the worker limit
				sem <- token{}
				go func(pm proto.Message) {
					labels, err := getLabels(ctx, pm)
					if err != nil {
						logging.Warningf(ctx, "listChromeBrowserLabels: Error getting labels")
					} else {
						// blocks until consumed
						queue <- labels
					}
					// semaphore release
					<-sem
				}(pm)
			}
			if pageToken == "" {
				break
			}
		}

		// blocks until all semaphores are released
		for n := workerLimit; n > 0; n-- {
			sem <- token{}
		}
		close(queue)
	}()

	// aggregate results
	devicesLabels = make([]*ufsAPI.DeviceLabels, 0)
	for labels := range queue {
		devicesLabels = append(devicesLabels, labels)
	}

	if err != nil {
		return nil, err
	}
	return devicesLabels, nil
}

func getChromeBrowserLabels(ctx context.Context, hostname string) (*ufsAPI.DeviceLabels, error) {
	// Find LSE for hostname/asset tag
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

	return getMachineLSELabels(ctx, lse)
}

func getChromeOSLabels(ctx context.Context, hostname string) (*ufsAPI.DeviceLabels, error) {
	// Find LSE for hostname/asset tag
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
		return getSchedulingUnitLabels(ctx, su)
	}

	return getMachineLSELabels(ctx, lse)
}

func getMachineLSELabels(ctx context.Context, lse *ufspb.MachineLSE) (*ufsAPI.DeviceLabels, error) {
	// Get data based on device type
	if lse.GetChromeBrowserMachineLse() != nil {
		return getBrowserHostLabels(lse), nil
	} else if lse.GetChromeosMachineLse() != nil {
		device, err := controller.GetChromeOSDeviceData(ctx, "", lse.GetName())
		if err != nil {
			return nil, errors.Annotate(err, "failed to get chromeos device data").Err()
		}
		return getChromeOSBotLabels(ctx, device), nil
	} else if lse.GetAttachedDeviceLse() != nil {
		device, err := controller.GetAttachedDeviceData(ctx, lse)
		if err != nil {
			return nil, errors.Annotate(err, "failed to get attached device data").Err()
		}
		return getAttachedDeviceLabels(ctx, device), nil

	}
	return nil, fmt.Errorf("no valid device found")
}

func getBrowserVMLabels(vm *ufspb.VM) *ufsAPI.DeviceLabels {
	state := dutstate.ConvertFromUFSState(vm.GetResourceState()).String()
	zone := vm.GetZone()
	return getBrowserLabelsResponse(vm.GetName(), state, zone)
}

func getBrowserHostLabels(lse *ufspb.MachineLSE) *ufsAPI.DeviceLabels {
	state := dutstate.ConvertFromUFSState(lse.GetResourceState()).String()
	zone := lse.GetZone()
	return getBrowserLabelsResponse(lse.GetName(), state, zone)
}

func getBrowserLabelsResponse(hostname, state, zone string) *ufsAPI.DeviceLabels {
	return &ufsAPI.DeviceLabels{
		Hostname: hostname,
		Labels: map[string]*ufsAPI.LabelValues{
			"ufs_state": {Value: []string{state}},
			// Duplicate state to dut_state to reuse analytics logic built for ChromeOS lab
			"dut_state": {Value: []string{state}},
			"ufs_zone":  {Value: []string{zone}},
		},
	}
}

func getSchedulingUnitLabels(ctx context.Context, su *ufspb.SchedulingUnit) (*ufsAPI.DeviceLabels, error) {
	dims, err := getSchedulingUnitSwarmingDimensions(ctx, su)
	if err != nil {
		return nil, err
	}
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = su.GetName()
	// botstate labels from library
	dutstate := schedulingunit.GetSchedulingUnitBotState(su)
	for k, v := range dutstate {
		deviceLabels.Labels[k] = &ufsAPI.LabelValues{Value: v}
	}
	return deviceLabels, nil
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

func getChromeOSBotLabels(ctx context.Context, deviceData *ufspb.ChromeOSDeviceData) *ufsAPI.DeviceLabels {
	dims := getChromeOSBotSwarmingDimensions(ctx, deviceData)
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = deviceData.GetLabConfig().GetName()

	// botstate labels from shivas internal-print-bot-info
	d := deviceData.GetDutV1()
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
	return deviceLabels
}

func getChromeOSBotSwarmingDimensions(ctx context.Context, deviceData *ufspb.ChromeOSDeviceData) *swarming.Dimensions {
	r := func(e error) {
		logging.Warningf(ctx, "Problem getting device data for DUT %s: %s", deviceData.GetLabConfig().GetName(), e.Error())
	}
	dutState := dutstate.Info{
		State:    dutstate.ConvertFromUFSState(deviceData.GetLabConfig().GetResourceState()),
		Time:     deviceData.GetLabConfig().GetUpdateTime().Seconds,
		DeviceId: deviceData.GetLabConfig().GetMachines()[0],
	}
	dims := dut.GetDUTBotDims(ctx, r, dutState, deviceData)
	return &dims
}

func getAttachedDeviceLabels(ctx context.Context, deviceData *ufsAPI.AttachedDeviceData) *ufsAPI.DeviceLabels {
	dims := getAttachedDeviceSwarmingDimensions(ctx, deviceData)
	deviceLabels := convertSwarmingDimensionsToDeviceLabels(dims)
	deviceLabels.Hostname = deviceData.GetLabConfig().GetName()
	// botstate labels from shivas internal-print-bot-info
	deviceLabels.Labels["lab_config_version_index"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetLabConfig().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
	deviceLabels.Labels["dut_state_version_index"] = &ufsAPI.LabelValues{Value: []string{deviceData.GetDutState().GetUpdateTime().AsTime().Format(util.TimestampBasedVersionKeyFormat)}}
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
