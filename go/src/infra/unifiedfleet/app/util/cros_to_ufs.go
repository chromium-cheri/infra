// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"strings"

	"github.com/golang/protobuf/proto"

	invV2Api "infra/appengine/cros/lab_inventory/api/v1"
	ufspb "infra/unifiedfleet/api/v1/proto"
	ufsCros "infra/unifiedfleet/api/v1/proto/chromeos/lab"
)

const (
	standardLSEPrototype   = "atl-lab:standard"
	labstationLSEPrototype = "atl-lab:labstation"
	cameraLSEPrototype     = "acs-lab:camera"
	wifiLSEPrototype       = "acs-lab:wificell"
)

// ToOSMachineLSEs converts cros inventory data to UFS LSEs for ChromeOS machines.
func ToOSMachineLSEs(labConfigs []*invV2Api.ListCrosDevicesLabConfigResponse_LabConfig) []*ufspb.MachineLSE {
	lses := make([]*ufspb.MachineLSE, 0, len(labConfigs))
	for _, lc := range labConfigs {
		lsePt := getLSEPrototypeByLabConfig(lc)
		lse := &ufspb.MachineLSE_ChromeosMachineLse{}
		hostname := ""
		if lc.GetConfig().GetDut() != nil {
			hostname = lc.GetConfig().GetDut().GetHostname()
			lse = &ufspb.MachineLSE_ChromeosMachineLse{
				ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
					ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
						DeviceLse: &ufspb.ChromeOSDeviceLSE{
							Device: &ufspb.ChromeOSDeviceLSE_Dut{
								Dut: copyDUT(lc),
							},
						},
					},
				},
			}
		} else if lc.GetConfig().GetLabstation() != nil {
			hostname = lc.GetConfig().GetLabstation().GetHostname()
			lse = &ufspb.MachineLSE_ChromeosMachineLse{
				ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
					ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
						DeviceLse: &ufspb.ChromeOSDeviceLSE{
							Device: &ufspb.ChromeOSDeviceLSE_Labstation{
								Labstation: copyLabstation(lc),
							},
						},
					},
				},
			}
		}
		lses = append(lses, &ufspb.MachineLSE{
			Name:                hostname,
			MachineLsePrototype: lsePt,
			Hostname:            hostname,
			Machines:            []string{lc.GetConfig().GetId().GetValue()},
			UpdateTime:          lc.GetUpdatedTime(),
			Lse:                 lse,
		})
	}
	return lses
}

func copyDUT(lc *invV2Api.ListCrosDevicesLabConfigResponse_LabConfig) *ufsCros.DeviceUnderTest {
	dut := lc.GetConfig().GetDut()
	if dut == nil {
		return nil
	}
	s := proto.MarshalTextString(dut)
	var newDUT ufsCros.DeviceUnderTest
	proto.UnmarshalText(s, &newDUT)
	return &newDUT
}

func copyLabstation(lc *invV2Api.ListCrosDevicesLabConfigResponse_LabConfig) *ufsCros.Labstation {
	l := lc.GetConfig().GetLabstation()
	if l == nil {
		return nil
	}
	s := proto.MarshalTextString(l)
	var newL ufsCros.Labstation
	proto.UnmarshalText(s, &newL)
	return &newL
}

func getLabByHostname(hostname string) ufspb.Lab {
	if strings.HasPrefix(hostname, "chromeos2") || strings.HasPrefix(hostname, "chromeos4") || strings.HasPrefix(hostname, "chromeos6") {
		return ufspb.Lab_LAB_CHROMEOS_ATLANTIS
	}
	if strings.HasPrefix(hostname, "chromeos1") {
		return ufspb.Lab_LAB_CHROMEOS_SANTIAM
	}
	// It's probably wrong as it doesn't consider other ChromeOS lab. Temporarily set all other labs to lindavista
	return ufspb.Lab_LAB_CHROMEOS_LINDAVISTA
}

func getLSEPrototypeByLabConfig(lc *invV2Api.ListCrosDevicesLabConfigResponse_LabConfig) string {
	c := lc.GetConfig().GetDut()
	if c == nil {
		return labstationLSEPrototype
	}
	// Only limit special LSE Prototypes to ACS lab
	if getLabByHostname(c.GetHostname()) == ufspb.Lab_LAB_CHROMEOS_LINDAVISTA {
		if c.GetPeripherals().GetWifi() != nil {
			return wifiLSEPrototype
		}
		if c.GetPeripherals().GetCamerabox() {
			return cameraLSEPrototype
		}
	}
	return standardLSEPrototype
}

// GetOSMachineLSEPrototypes returns the pre-defined machine lse prototypes for ChromeOS machines.
func GetOSMachineLSEPrototypes() []*ufspb.MachineLSEPrototype {
	return []*ufspb.MachineLSEPrototype{
		{
			Name: standardLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_SERVO,
					Min:            1,
					Max:            1,
				},
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_RPM,
					Min:            1,
					Max:            1,
				},
			},
		},
		{
			Name: labstationLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_RPM,
					Min:            1,
					Max:            1,
				},
			},
		},
		{
			Name: cameraLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_SERVO,
					Min:            1,
					Max:            1,
				},
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_CAMERA,
					Min:            1,
					Max:            1,
				},
			},
		},
		{
			Name: wifiLSEPrototype,
			PeripheralRequirements: []*ufspb.PeripheralRequirement{
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_SERVO,
					Min:            1,
					Max:            1,
				},
				{
					PeripheralType: ufspb.PeripheralType_PERIPHERAL_TYPE_WIFICELL,
					Min:            1,
					Max:            1,
				},
			},
		},
	}
}
