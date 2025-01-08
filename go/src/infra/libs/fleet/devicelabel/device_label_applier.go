// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	"fmt"
	"strings"

	"infra/libs/fleet"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufslabconfigpb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

var noArcBoardMap = map[string]bool{
	"fizz-labstation":  true,
	"guado_labstation": true,
}

func applyArc(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	_, ok := noArcBoardMap[data.GetMachine().GetChromeosMachine().GetBuildTarget()]
	arc := !ok
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{boolToSwarmingString(arc)},
	}, nil
}

func applyAudioBeamforming(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{s.GetAudioBeamforming()},
	}, nil
}

func applyAudioBox(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	p := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{boolToSwarmingString(p.GetAudio().GetAudioBox())},
	}, nil
}

func applyAudioCable(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	p := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{boolToSwarmingString(p.GetAudio().GetAudioCable())},
	}, nil
}

func applyAudioLoopbackDongle(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{peripheralStateToBoolString(s.GetAudioLoopbackDongle())},
	}, nil
}

func applyBluetoothState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{hardwareStateToSwarmingString(s.GetBluetoothState())},
	}, nil
}

func applyCellularModemState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{hardwareStateToSwarmingString(s.GetCellularModemState())},
	}, nil
}

func applyChameleonState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{s.GetChameleon().String()},
	}, nil
}

func applyCr50Phase(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{s.GetCr50Phase().String()},
	}, nil
}

func applyPeripheralWifiState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{s.GetWifiPeripheralState().String()},
	}, nil
}

func applyServo(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{peripheralStateToBoolString(s.GetServo())},
	}, nil
}

func applyServoState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{s.GetServo().String()},
	}, nil
}

func applyServoUSBState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{hardwareStateToSwarmingString(s.GetServoUsbState())},
	}, nil
}

func applyWorkingBluetoothBTPeer(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	s := data.GetDutState()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{fmt.Sprint(s.GetWorkingBluetoothBtpeer())},
	}, nil
}

func applyBluetooth(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	hasBluetooth := data.GetMachine().GetChromeosMachine().GetHasWifiBt()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{boolToSwarmingString(hasBluetooth)},
	}, nil
}

func applyCbx(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	hasCbx := data.GetMachine().GetChromeosMachine().GetIsCbx()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{boolToSwarmingString(hasCbx)},
	}, nil
}

func applyFingerprint(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	// TODO: change the source from asset info to machine info
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{},
	}, nil
}

func applyBoard(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	board := data.GetMachine().GetChromeosMachine().GetBuildTarget()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{board},
	}, nil
}

func applyModel(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	model := data.GetMachine().GetChromeosMachine().GetModel()
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{model},
	}, nil
}

func applyLicense(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	dut := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	for _, l := range dut.GetLicenses() {
		values.SwarmingLabels = append(values.SwarmingLabels, l.GetType().String())
	}
	return values, nil
}

func applyPool(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	dut := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	for _, p := range dut.GetPools() {
		values.SwarmingLabels = append(values.SwarmingLabels, p)
	}
	return values, nil
}

func applyCableAudiojack(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	cableValue := cableToBoolString(peri.GetCable(), ufslabconfigpb.CableType_CABLE_AUDIOJACK)
	if len(cableValue) > 0 {
		values.SwarmingLabels = append(values.SwarmingLabels, cableValue)
	}
	return values, nil
}

func applyCableHDMIAudio(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	cableValue := cableToBoolString(peri.GetCable(), ufslabconfigpb.CableType_CABLE_HDMIAUDIO)
	if len(cableValue) > 0 {
		values.SwarmingLabels = append(values.SwarmingLabels, cableValue)
	}
	return values, nil
}

func applyCableUSBAudio(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	cableValue := cableToBoolString(peri.GetCable(), ufslabconfigpb.CableType_CABLE_USBAUDIO)
	if len(cableValue) > 0 {
		values.SwarmingLabels = append(values.SwarmingLabels, cableValue)
	}
	return values, nil
}

func applyChameleonTrrsType(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if trrsType := peri.GetChameleon().GetTrrsType(); trrsType != ufslabconfigpb.Chameleon_TRRS_TYPE_UNSPECIFIED {
		values.SwarmingLabels = append(values.SwarmingLabels, trrsTypeToSwarmingString(trrsType))
	}
	return values, nil
}

func applyWifiOnSite(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if zone := data.GetMachine().GetLocation().GetZone(); zone != ufspb.Zone_ZONE_IAD65_OS {
		values.SwarmingLabels = append(values.SwarmingLabels, trueString)
	}
	return values, nil
}

func applyWificell(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if wifi := peri.GetWifi(); wifi != nil {
		if wifi.GetWificell() {
			values.SwarmingLabels = append(values.SwarmingLabels, trueString)
		}
	}
	return values, nil
}

func applyHWIDSku(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if hwidsku := data.GetHwidData().GetSku(); hwidsku != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, hwidsku)
	}
	return values, nil
}

func applyPhase(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	// TODO: change the source from manufacturing config info to hwid info
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	return values, nil
}

func applyStylus(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if stylus := data.GetHwidData().GetStylus(); stylus {
		values.SwarmingLabels = append(values.SwarmingLabels, trueString)
	}
	return values, nil
}

func applyTouchpad(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if touchpad := data.GetHwidData().GetTouchpad(); touchpad {
		values.SwarmingLabels = append(values.SwarmingLabels, trueString)
	}
	return values, nil
}

func applyTouchscreen(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if touchscreen := data.GetHwidData().GetTouchscreen(); touchscreen {
		values.SwarmingLabels = append(values.SwarmingLabels, trueString)
	}
	return values, nil
}

func applyVariant(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if v := data.GetHwidData().GetVariant(); v != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, v)
	}
	return values, nil
}

func applyWifiChip(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	// TODO: change the source from manufacturing config info to hwid info
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	return values, nil
}

func applyRaccEnabledStatus(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if v := data.GetHwidData().GetRaccEnabledStatus(); v != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, v)
	}
	return values, nil
}

func applyDLMSkuID(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if v := data.GetMachine().GetChromeosMachine().GetDlmSkuId(); v != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, v)
	}
	return values, nil
}

func applyFingerprintBoard(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if v := data.GetDutState().GetFingerprintBoard(); v != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, v)
	}
	return values, nil
}

func applyModemType(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	t := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetModeminfo().GetType()
	if t != ufslabconfigpb.ModemType_MODEM_TYPE_UNSPECIFIED {
		values.SwarmingLabels = append(values.SwarmingLabels, t.String())
	}
	return values, nil
}

func applyServoComponent(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	c := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals().GetServo().GetServoComponent()
	values.SwarmingLabels = append(values.SwarmingLabels, c...)
	return values, nil
}

func applySku(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	if sku := data.GetMachine().GetChromeosMachine().GetSku(); sku != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, sku)
	}
	return values, nil
}

func applySupportedCarriers(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	for _, c := range peri.GetSupportedCarriers() {
		values.SwarmingLabels = append(values.SwarmingLabels, fmt.Sprintf("CARRIER_%s", strings.ToUpper(c)))
	}
	return values, nil
}

func applyWifiRouterFeatures(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	for _, f := range peri.Wifi.GetWifiRouterFeatures() {
		values.SwarmingLabels = append(values.SwarmingLabels, f.String())
	}
	return values, nil
}

func applyWifiRouterModels(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	for _, r := range peri.Wifi.GetWifiRouters() {
		if r.GetModel() != "" {
			values.SwarmingLabels = append(values.SwarmingLabels, r.GetModel())
		}
	}
	return values, nil
}

func applyWifiState(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	return &fleet.SchedulableValue{
		SwarmingLabels: []string{hardwareStateToSwarmingString(data.GetDutState().GetWifiState())},
	}, nil
}

func applyBotSize(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	hive := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetHive()
	if strings.HasSuffix(hive, "large") || !strings.HasPrefix(hive, "cloudbots") {
		values.SwarmingLabels = append(values.SwarmingLabels, "BOT_SIZE_LARGE")
	}
	return values, nil
}

func applyCameraboxFacing(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	if facing := peri.GetCameraboxInfo().GetFacing(); facing != ufslabconfigpb.Camerabox_FACING_UNKNOWN {
		values.SwarmingLabels = append(values.SwarmingLabels, fmt.Sprintf("CAMERABOX_%s", facing.String()))
	}
	return values, nil
}

func applyCarrier(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	if peri.GetCarrier() != "" {
		values.SwarmingLabels = append(values.SwarmingLabels, fmt.Sprintf("CARRIER_%s", strings.ToUpper(peri.GetCarrier())))
	}
	return values, nil
}

func applyChameleonConnectionTypes(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
	values := &fleet.SchedulableValue{
		SwarmingLabels: nil,
	}
	peri := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	for _, c := range peri.GetChameleon().GetChameleonConnectionTypes() {
		if c != ufslabconfigpb.ChameleonConnectionType_CHAMELEON_CONNECTION_TYPE_INVALID {
			values.SwarmingLabels = append(values.SwarmingLabels, c.String())
		}
	}
	return values, nil
}

// TODO: Device config-based label generation needs some refactoring in UFS
//
// func applyCTSABI(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
// 	values := &fleet.SchedulableValue{
// 		SwarmingLabels: nil,
// 	}
// 	devConfig := data.GetDe
// 	return values, nil
// }

// func applyCTSCPU(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
// 	values := &fleet.SchedulableValue{
// 		SwarmingLabels: nil,
// 	}
// 	return values, nil
// }

// func applyDeviceStability(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
// 	values := &fleet.SchedulableValue{
// 		SwarmingLabels: nil,
// 	}
// 	return values, nil
// }

// func applyPower(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
// 	values := &fleet.SchedulableValue{
// 		SwarmingLabels: nil,
// 	}
// 	return values, nil
// }

// func applyStorage(data *ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error) {
// 	values := &fleet.SchedulableValue{
// 		SwarmingLabels: nil,
// 	}
// 	return values, nil
// }
