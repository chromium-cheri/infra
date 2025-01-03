// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	"infra/libs/fleet"
	ufspb "infra/unifiedfleet/api/v1/models"
)

type Registration struct {
	name          string
	schedulableID string
	source        fleet.DeviceLabel_SOURCE
	reasonToAdd   string
	owner         string

	// The func to set the value of this device label
	getValue applyValueFunc
}

type applyValueFunc func(*ufspb.ChromeOSDeviceData) (*fleet.SchedulableValue, error)

var labelRegs = []*Registration{
	{
		name:          "arc",
		schedulableID: "label-arc",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Decided by model, from DT's manual input or HaRT if the former doesn't exist",
		getValue:      applyArc,
	},
	{
		name:          "audio_beamforming",
		schedulableID: "label-audio_beamforming",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "Not sure",
		getValue:      applyAudioBeamforming,
	},
	{
		name:          "audio_box",
		schedulableID: "label-audio_box",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyAudioBox,
	},
	{
		name:          "audio_cable",
		schedulableID: "label-audio_cable",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyAudioCable,
	},
	{
		name:          "audio_loopback_dongle",
		schedulableID: "label-audio_loopback_dongle",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "Not sure",
		getValue:      applyAudioLoopbackDongle,
	},
	{
		name:          "bluetooth_state",
		schedulableID: "label-bluetooth_state",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The State of peripheral bluetooth",
		getValue:      applyBluetoothState,
	},
	{
		name:          "cellular_modem_state",
		schedulableID: "label-cellular_modem_state",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The state of peripheral cellular modem ",
		getValue:      applyCellularModemState,
	},
	{
		name:          "chameleon_state",
		schedulableID: "label-chameleon_state",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The state of peripheral chameleon",
		getValue:      applyChameleonState,
	},
	{
		name:          "cr50_phase",
		schedulableID: "label-cr50_phase",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "Indicating the cr50 phase",
		getValue:      applyCr50Phase,
	},
	{
		name:          "peripheral_wifi_state",
		schedulableID: "label-peripheral_wifi_state",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The state of peripheral wifi",
		getValue:      applyPeripheralWifiState,
	},
	{
		name:          "servo",
		schedulableID: "label-servo",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "If servo exist or not",
		getValue:      applyServo,
	},
	{
		name:          "servo_state",
		schedulableID: "label-servo_state",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The state of peripheral servo",
		getValue:      applyServoState,
	},
	{
		name:          "servo_usb_state",
		schedulableID: "label-servo_usb_state",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The state of peripheral servo usb",
		getValue:      applyServoUSBState,
	},
	{
		name:          "working_bluetooth_btpeer",
		schedulableID: "label-working_bluetooth_btpeer",
		source:        fleet.DeviceLabel_SOURCE_AUTO_DETECTED,
		reasonToAdd:   "The number of working bluetooth btpeer",
		getValue:      applyWorkingBluetoothBTPeer,
	},
	{
		name:          "bluetooth",
		schedulableID: "label-bluetooth",
		source:        fleet.DeviceLabel_SOURCE_HART,
		reasonToAdd:   "Indicate if the device has bluetooth",
		getValue:      applyBluetooth,
	},
	{
		name:          "cbx",
		schedulableID: "label-cbx",
		source:        fleet.DeviceLabel_SOURCE_HART,
		reasonToAdd:   "If the device has cbx feature or not",
		getValue:      applyCbx,
	},
	{
		name:          "fingerprint",
		schedulableID: "label-fingerprint",
		source:        fleet.DeviceLabel_SOURCE_HART,
		reasonToAdd:   "if the device has fingerprint or not",
		getValue:      applyFingerprint,
	},
	{
		name:          "board",
		schedulableID: "label-board",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "The board of the device, if it's empty, inherit its value from HaRT",
		getValue:      applyBoard,
	},
	{
		name:          "model",
		schedulableID: "label-model",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "The model of the device, if it's empty, inherit its value from HaRT",
		getValue:      applyModel,
	},
	{
		name:          "license",
		schedulableID: "label-license",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "A temporary windows license indicator",
		getValue:      applyLicense,
	},
	{
		name:          "pool",
		schedulableID: "label-pool",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "The logical pool that the device is in",
		getValue:      applyPool,
	},
	{
		name:          "cabel_audiojack",
		schedulableID: "label-test_audiojack",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyCableAudiojack,
	},
	{
		name:          "cabel_hdmiaudio",
		schedulableID: "label-test_hdmiaudio",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyCableHDMIAudio,
	},
	{
		name:          "cabel_usbaudio",
		schedulableID: "label-test_usbaudio",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyCableUSBAudio,
	},
	{
		name:          "wifi_on_site",
		schedulableID: "label-wifi_on_site",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Only Google Datacenter IAD65 doesn't have wifi network setup for test yet, See b/343614317 for details.",
		getValue:      applyWifiOnSite,
	},
	{
		name:          "chameleon_trrs_type",
		schedulableID: "label-trrs_type",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyChameleonTrrsType,
	},
	{
		name:          "wificell",
		schedulableID: "label-wificell",
		source:        fleet.DeviceLabel_SOURCE_MANUAL_INPUT,
		reasonToAdd:   "Not sure",
		getValue:      applyWificell,
	},
	{
		name:          "hwid_sku",
		schedulableID: "label-hwid_sku",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyHWIDSku,
	},
	{
		name:          "phase",
		schedulableID: "label-phase",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyPhase,
	},
	{
		name:          "stylus",
		schedulableID: "label-stylus",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyStylus,
	},
	{
		name:          "touchpad",
		schedulableID: "label-touchpad",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyTouchpad,
	},
	{
		name:          "touchscreen",
		schedulableID: "label-touchscreen",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyTouchscreen,
	},
	{
		name:          "variant",
		schedulableID: "label-variant",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyVariant,
	},
	{
		name:          "wifichip",
		schedulableID: "label-wifi_chip",
		source:        fleet.DeviceLabel_SOURCE_HWID_SERVER,
		reasonToAdd:   "Not sure",
		getValue:      applyWifiChip,
	},
}
