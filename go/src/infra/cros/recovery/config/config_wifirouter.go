// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/known/durationpb"
	"infra/cros/recovery/tlw"
)

func wifiRouterRepairPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			// Initial actions to prepare for device-specific actions.
			"Set WifiRouter state to BROKEN",
			"Device is ping-able",
			"Identify Wifi Router Device Type",

			// Actions only executed for specific device types.
			"(CHROMEOS_GALE) Gale device checks",
			"(OPENWRT) OpenWrt device checks",
			"(ASUSWRT) AsusWrt device checks",

			// General final actions done for all device types.
			"Reboot device",
			"Set WifiRouter state to WORKING",
		},
		Actions: map[string]*Action{
			// Generic AP actions.
			"Set WifiRouter state to BROKEN": {
				ExecName: "wifi_router_set_state",
				ExecExtraArgs: []string{
					fmt.Sprintf("state:%d", tlw.WifiRouterHost_BROKEN),
				},
			},
			"Set WifiRouter state to WORKING": {
				ExecName: "wifi_router_set_state",
				ExecExtraArgs: []string{
					fmt.Sprintf("state:%d", tlw.WifiRouterHost_WORKING),
				},
			},
			"Device is ping-able": {
				ExecName:    "cros_ping",
				ExecTimeout: &durationpb.Duration{Seconds: 15},
			},
			"Identify Wifi Router Device Type": {
				Docs: []string{
					"Identifies the device type of the test AP by probing the device over ssh.",
					"APs that fail to be identified as one of the supported device types will be left in a broken state.",
				},
				ExecName: "wifi_router_identify_device_type",
			},
			"Reboot device": {
				Dependencies: []string{
					"Identify Wifi Router Device Type",
				},
				ExecName:    "wifi_router_reboot",
				ExecTimeout: &durationpb.Duration{Seconds: 180},
			},

			// Device type conditions.
			"Device is ChromeOS Gale Test AP": {
				Dependencies: []string{
					"Identify Wifi Router Device Type",
				},
				ExecName: "wifi_router_device_type_in_list",
				ExecExtraArgs: []string{
					buildWifiRouterDeviceTypesArg(tlw.APDeviceType_AP_DEVICE_TYPE_CHROMEOS_GALE),
				},
			},
			"Device is OpenWrt Test AP": {
				Dependencies: []string{
					"Identify Wifi Router Device Type",
				},
				ExecName: "wifi_router_device_type_in_list",
				ExecExtraArgs: []string{
					buildWifiRouterDeviceTypesArg(tlw.APDeviceType_AP_DEVICE_TYPE_OPENWRT),
				},
			},
			"Device is AsusWrt Test AP": {
				Dependencies: []string{
					"Identify Wifi Router Device Type",
				},
				ExecName: "wifi_router_device_type_in_list",
				ExecExtraArgs: []string{
					buildWifiRouterDeviceTypesArg(tlw.APDeviceType_AP_DEVICE_TYPE_ASUSWRT),
				},
			},

			// ChromeOS Gale actions.
			"(CHROMEOS_GALE) Gale device checks": {
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				Dependencies: []string{
					"(CHROMEOS_GALE) Device is on stable-version",
					"(CHROMEOS_GALE) Device has required wifi tools",
					"(CHROMEOS_GALE) Device has 50 percent tmp diskspace",
					"(CHROMEOS_GALE) Device has 50 percent stateful partition diskspace",
					"(CHROMEOS_GALE) Update lab data",
				},
			},
			"(CHROMEOS_GALE) Device is on stable-version": {
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				ExecName: "cros_is_on_stable_version",
				ExecExtraArgs: []string{
					"device_type:wifi_router",
				},
				RecoveryActions: []string{
					"Provision WifiRouter to stable version",
				},
			},
			"(CHROMEOS_GALE) Update lab data": {
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				// No dependencies since all gales have the same hardcoded data.
				ExecName: "wifi_router_update_lab_data",
			},
			"(CHROMEOS_GALE) Device has required wifi tools": {
				Docs: []string{
					"check whether wifirouter critical tools present: ",
					"tcpdump, hostapd, dnsmasq, netperf, iperf, iw",
				},
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				Dependencies: []string{
					"cros_ssh",
				},
				ExecName: "cros_is_tool_present",
				ExecExtraArgs: []string{
					"tools:tcpdump,hostapd,dnsmasq,netperf,iperf,iw",
				},
				RecoveryActions: []string{
					"Provision WifiRouter to stable version",
				},
			},
			"(CHROMEOS_GALE) Provision WifiRouter to stable version": {
				Docs: []string{
					"Install wifirouter stable os.",
					"Currently only has one version",
				},
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				ExecName: "cros_provision",
				ExecExtraArgs: []string{
					"device_type:wifi_router",
				},
				ExecTimeout: &durationpb.Duration{Seconds: 3600},
			},
			"(CHROMEOS_GALE) Device has 50 percent tmp diskspace": {
				Docs: []string{
					"Check if there are more than 50 percent of diskspace in /tmp",
				},
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				Dependencies: []string{
					"(CHROMEOS_GALE) Device is on stable-version",
				},
				ExecName: "cros_has_enough_storage_space_percentage",
				ExecExtraArgs: []string{
					"path:/tmp",
					"expected:50",
				},
				RecoveryActions: []string{
					"(CHROMEOS_GALE) Clean up tmp space",
					"(CHROMEOS_GALE) Provision WifiRouter to stable version",
				},
			},
			"(CHROMEOS_GALE) Clean up tmp space": {
				Docs: []string{
					"Clean up tmp space",
				},
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				ExecName: "cros_run_shell_command",
				ExecExtraArgs: []string{
					"rm -Rf /tmp/*",
				},
			},
			"(CHROMEOS_GALE) Device has 50 percent stateful partition diskspace": {
				Docs: []string{
					"Check if there are more than 50 percent of diskspace in /mnt/stateful_partition",
				},
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				Dependencies: []string{
					"(CHROMEOS_GALE) Device is on stable-version",
				},
				ExecName: "cros_has_enough_storage_space_percentage",
				ExecExtraArgs: []string{
					"path:/mnt/stateful_partition",
					"expected:50",
				},
				RecoveryActions: []string{
					"(CHROMEOS_GALE) Clean up stateful sub space",
					"(CHROMEOS_GALE) Provision WifiRouter to stable version",
				},
			},
			"(CHROMEOS_GALE) Clean up stateful sub space": {
				Docs: []string{
					"Clean up  /mnt/stateful_partition/home/.shadow ,/mnt/stateful_partition/dev_image/telemetry space",
				},
				Conditions: []string{
					"Device is ChromeOS Gale Test AP",
				},
				ExecName: "cros_run_shell_command",
				ExecExtraArgs: []string{
					"rm -Rf /mnt/stateful_partition/home/.shadow /mnt/stateful_partition/dev_image/telemetry",
				},
			},

			// OpenWrt actions.
			"(OPENWRT) OpenWrt device checks": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				Dependencies: []string{
					"(OPENWRT) Device has expected OS image",
					"(OPENWRT) Update lab data",
				},
			},
			"(OPENWRT) Device has expected OS image": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				Dependencies: []string{
					"(OPENWRT) Identify expected OS image",
				},
				RecoveryActions: []string{
					"(OPENWRT) Update OS image with expected image",
				},
				ExecName: "wifi_router_openwrt_has_expected_image",
			},
			"(OPENWRT) Update lab data": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				Dependencies: []string{
					"(OPENWRT) Device has expected OS image",
					"(OPENWRT) Fetch build info from device",
				},
				ExecName: "wifi_router_update_lab_data",
			},
			"(OPENWRT) Identify expected OS image": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				Dependencies: []string{
					"(OPENWRT) Fetch build info from device",
					"(OPENWRT) Fetch image config from GCS",
				},
				ExecName: "wifi_router_openwrt_identify_expected_image",
			},
			"(OPENWRT) Fetch build info from device": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				ExecName: "wifi_router_openwrt_fetch_build_info",
			},
			"(OPENWRT) Fetch image config from GCS": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				Dependencies: []string{
					"(OPENWRT) Fetch build info from device",
				},
				ExecName: "wifi_router_openwrt_fetch_config",
			},
			"(OPENWRT) Update OS image with expected image": {
				Conditions: []string{
					"Device is OpenWrt Test AP",
				},
				Dependencies: []string{
					"(OPENWRT) Identify expected OS image",
				},
				ExecName:    "wifi_router_openwrt_update_to_expected_image",
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},

			// AsusWrt actions.
			"(ASUSWRT) AsusWrt device checks": {
				Conditions: []string{
					"Device is AsusWrt Test AP",
				},
				Dependencies: []string{
					"(ASUSWRT) Update lab data",
				},
			},
			"(ASUSWRT) Update lab data": {
				Conditions: []string{
					"Device is AsusWrt Test AP",
				},
				Dependencies: []string{
					"(ASUSWRT) Fetch model from device",
				},
				ExecName: "wifi_router_update_lab_data",
			},
			"(ASUSWRT) Fetch model from device": {
				Conditions: []string{
					"Device is AsusWrt Test AP",
				},
				ExecName: "wifi_router_asuswrt_fetch_model",
			},
		},
	}
}

func buildWifiRouterDeviceTypesArg(deviceTypes ...tlw.APDeviceType) string {
	var argValue []string
	for _, dt := range deviceTypes {
		argValue = append(argValue, fmt.Sprintf("%d", dt))
	}
	return fmt.Sprintf("device_types:%s", strings.Join(argValue, ","))
}
