// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/logging"

	iv2api "infra/appengine/cros/lab_inventory/api/v1"
	ufspb "infra/unifiedfleet/api/v1/models"
	device "infra/unifiedfleet/api/v1/models/chromeos/device"
	manufacturing "infra/unifiedfleet/api/v1/models/chromeos/manufacturing"
	"infra/unifiedfleet/app/config"
	"infra/unifiedfleet/app/external"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/model/state"
)

// GetChromeOSDeviceData returns ChromeOSDeviceData for the given id/hostname from InvV2 and UFS.
func GetChromeOSDeviceData(ctx context.Context, id, hostname string) (*ufspb.ChromeOSDeviceData, error) {
	var lse *ufspb.MachineLSE
	var err error
	if hostname != "" {
		lse, err = GetMachineLSE(ctx, hostname)
		if err != nil {
			return nil, err
		}
		id = lse.GetMachines()[0]
	} else {
		machinelses, err := inventory.QueryMachineLSEByPropertyName(ctx, "machine_ids", id, false)
		if err != nil {
			return nil, err
		}
		lse = machinelses[0]
	}
	dutState, err := state.GetDutState(ctx, id)
	if err != nil {
		logging.Warningf(ctx, "DutState for %s not found. Error: %s", id, err)
	}
	machine, err := GetMachine(ctx, id)
	if err != nil {
		logging.Errorf(ctx, "Machine for %s not found. Error: %s", id, err)
		return &ufspb.ChromeOSDeviceData{
			LabConfig: lse,
		}, nil
	}
	invV2Client, err := getInventoryV2Client(ctx)
	if err != nil {
		logging.Errorf(ctx, "Failed to InvV2Client. Error: %s", err)
		return &ufspb.ChromeOSDeviceData{
			LabConfig: lse,
		}, nil
	}
	devConfig, err := getDeviceConfig(ctx, invV2Client, machine)
	if err != nil {
		logging.Warningf(ctx, "DeviceConfig for %s not found. Error: %s", id, err)
	}
	hwid := machine.GetChromeosMachine().GetHwid()
	mfgConfig, err := getManufacturingConfig(ctx, invV2Client, hwid)
	if err != nil {
		logging.Warningf(ctx, "ManufacturingConfig for %s not found. Error: %s", hwid, err)
	}
	hwidData, err := getHwidData(ctx, invV2Client, hwid)
	if err != nil {
		logging.Warningf(ctx, "Hwid data for %s not found. Error: %s", hwid, err)
	}
	return &ufspb.ChromeOSDeviceData{
		LabConfig:           lse,
		Machine:             machine,
		DeviceConfig:        devConfig,
		ManufacturingConfig: mfgConfig,
		HwidData:            hwidData,
		DutState:            dutState,
	}, nil
}

// getDeviceConfig get device config form InvV2
func getDeviceConfig(ctx context.Context, inv2Client external.CrosInventoryClient, machine *ufspb.Machine) (*device.Config, error) {
	devConfigID, err := extractDeviceConfigID(machine)
	if err != nil {
		return nil, err
	}
	resp, err := inv2Client.GetDeviceConfig(ctx, &iv2api.GetDeviceConfigRequest{
		ConfigId: devConfigID,
	})
	if err != nil {
		return nil, err
	}
	hardwareFeatures := make([]device.Config_HardwareFeature, 0, len(resp.GetHardwareFeatures()))
	for _, val := range resp.GetHardwareFeatures() {
		hardwareFeatures = append(hardwareFeatures, device.Config_HardwareFeature(val))
	}
	videoAccelerationSupports := make([]device.Config_VideoAcceleration, 0, len(resp.GetVideoAccelerationSupports()))
	for _, val := range resp.GetVideoAccelerationSupports() {
		videoAccelerationSupports = append(videoAccelerationSupports, device.Config_VideoAcceleration(val))
	}
	devConfig := &device.Config{
		Id: &device.ConfigId{
			PlatformId: &device.PlatformId{Value: resp.GetId().GetPlatformId().GetValue()},
			ModelId:    &device.ModelId{Value: resp.GetId().GetModelId().GetValue()},
			VariantId:  &device.VariantId{Value: resp.GetId().GetVariantId().GetValue()},
			BrandId:    &device.BrandId{Value: resp.GetId().GetBrandId().GetValue()},
		},
		FormFactor:                device.Config_FormFactor(resp.GetFormFactor()),
		GpuFamily:                 resp.GetGpuFamily(),
		Graphics:                  device.Config_Graphics(resp.GetGraphics()),
		HardwareFeatures:          hardwareFeatures,
		Power:                     device.Config_PowerSupply(resp.GetPower()),
		Storage:                   device.Config_Storage(resp.GetStorage()),
		VideoAccelerationSupports: videoAccelerationSupports,
		Soc:                       device.Config_SOC(resp.GetSoc()),
		Tam:                       resp.GetTam(),
		Ee:                        resp.GetEe(),
		Odm:                       device.Config_ODM(resp.GetOdm()),
		OdmEmailGroup:             resp.GetOdmEmailGroup(),
		Oem:                       device.Config_OEM(resp.GetOem()),
		OemEmailGroup:             resp.GetOemEmailGroup(),
		SocEmailGroup:             resp.GetSocEmailGroup(),
		FirmwareConfiguration:     resp.GetFirmwareConfiguration(),
		Cpu:                       device.Config_Architecture(resp.GetCpu()),
		Ec:                        device.Config_EC(resp.GetEc()),
	}
	logging.Debugf(ctx, "InvV2 device config:\n %+v\nUFS device config:\n %+v ", resp, devConfig)
	return devConfig, err
}

// getManufacturingConfig get manufacturing config form InvV2
func getManufacturingConfig(ctx context.Context, inv2Client external.CrosInventoryClient, id string) (*manufacturing.Config, error) {
	resp, err := inv2Client.GetManufacturingConfig(ctx, &iv2api.GetManufacturingConfigRequest{
		Name: id,
	})
	if err != nil {
		return nil, err
	}
	mfgConfig := &manufacturing.Config{
		ManufacturingId: &manufacturing.ConfigID{Value: resp.GetManufacturingId().GetValue()},
		DevicePhase:     manufacturing.Config_Phase(resp.GetDevicePhase()),
		Cr50Phase:       manufacturing.Config_CR50Phase(resp.GetCr50Phase()),
		Cr50KeyEnv:      manufacturing.Config_CR50KeyEnv(resp.GetCr50KeyEnv()),
		WifiChip:        resp.GetWifiChip(),
		HwidComponent:   resp.GetHwidComponent(),
	}
	logging.Debugf(ctx, "InvV2 manufacturing config:\n %+v\nUFS manufacturing config:\n %+v ", resp, mfgConfig)
	return mfgConfig, err
}

// getHwidData get hwid data form InvV2
func getHwidData(ctx context.Context, inv2Client external.CrosInventoryClient, id string) (*ufspb.HwidData, error) {
	resp, err := inv2Client.GetHwidData(ctx, &iv2api.GetHwidDataRequest{
		Name: id,
	})
	if err != nil {
		return nil, err
	}
	hwidData := &ufspb.HwidData{
		Sku:     resp.GetSku(),
		Variant: resp.GetVariant(),
	}
	logging.Debugf(ctx, "InvV2 hwid data:\n %+v\nUFS hwid data:\n %+v ", resp, hwidData)
	return hwidData, err
}

func getInventoryV2Client(ctx context.Context) (external.CrosInventoryClient, error) {
	es, err := external.GetServerInterface(ctx)
	if err != nil {
		return nil, err
	}
	return es.NewCrosInventoryInterfaceFactory(ctx, config.Get(ctx).GetCrosInventoryHost())
}
