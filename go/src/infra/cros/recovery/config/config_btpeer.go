// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
)

func btpeerRepairPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Set state: BROKEN",
			"Device is pingable",
			"Device is SSHable",
			"Chameleond version is up to date",
			"Chameleond service is running",
			"Device has been rebooted recently",
			"Set state: WORKING",
		},
		Actions: map[string]*Action{
			"Set state: BROKEN": {
				Docs: []string{
					"The device state BROKEN.",
				},
				ExecName:      "btpeer_state_broken",
				RunControl:    RunControl_RUN_ONCE,
				MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
			},
			"Set state: WORKING": {
				Docs: []string{
					"The device state WORKING.",
				},
				ExecName:      "btpeer_state_working",
				RunControl:    RunControl_RUN_ONCE,
				MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
			},
			"Device is pingable": {
				Docs: []string{
					"Wait device to be pingable.",
					"Waiting time 15 seconds.",
				},
				ExecName:    "cros_ping",
				ExecTimeout: &durationpb.Duration{Seconds: 15},
				RunControl:  RunControl_ALWAYS_RUN,
			},
			"Device is SSHable": {
				Docs: []string{
					"Try to wait device to be sshable.",
					"Waiting time 150 seconds.",
				},
				ExecName:   "cros_ssh",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Device has been rebooted recently": {
				Docs: []string{
					"Checks the device's uptime and fails if it is not less than one day.",
					"Recovers by rebooting the device.",
				},
				ExecName: "btpeer_assert_uptime_is_less_than_duration",
				ExecExtraArgs: []string{
					"duration_min:1440",
				},
				RecoveryActions: []string{
					"Reboot device",
				},
			},
			"Reboot device": {
				Docs: []string{
					"Reboots the device over ssh and waits for the device to become ssh-able again.",
				},
				ExecName:    "btpeer_reboot",
				ExecTimeout: durationpb.New(5 * time.Minute),
				RunControl:  RunControl_ALWAYS_RUN,
			},
			"Chameleond version is up to date": {
				Docs: []string{
					"Checks if the chameleond version on the btpeer is outdated and updates it if it is.",
				},
				Dependencies: []string{
					"Fetch btpeer chameleond release config from GCS",
					"Identify expected chameleond release bundle",
					"Fetch installed chameleond bundle commit from btpeer",
					"Btpeer has expected chameleond bundle installed",
				},
				ExecName: "sample_pass",
			},
			"Fetch btpeer chameleond release config from GCS": {
				Docs: []string{
					"Retrieves the production btpeer chameleond config from GCS and stores it in the exec state for later reference.",
				},
				ExecName:   "btpeer_fetch_btpeer_chameleond_release_config",
				RunControl: RunControl_RUN_ONCE,
			},
			"Identify expected chameleond release bundle": {
				Docs: []string{
					"Identifies the expected chameleond release bundle based off of the config and DUT host.",
					"Note: For now this step ignores the DUT host and always selects the latest, non-next bundle.",
				},
				ExecName:   "btpeer_identify_expected_chameleond_release_bundle",
				RunControl: RunControl_RUN_ONCE,
			},
			"Fetch installed chameleond bundle commit from btpeer": {
				Docs: []string{
					"Retrieves the chameleond commit of the currently installed chameleond version from a log file on the btpeer.",
					"If it fails to retrieve the commit we assume the chameleond version is too old to have the needed log file and we recover by installing the expected chameleond bundle.",
				},
				ExecName: "btpeer_fetch_installed_chameleond_bundle_commit",
				RecoveryActions: []string{
					"Install expected chameleond release bundle and then reboot device",
				},
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Btpeer has expected chameleond bundle installed": {
				Docs: []string{
					"Checks if the installed chameleond commit matches the expected chameleond bundle commit.",
					"If the check fails, it attempts to recover by updating chameleond with the expected bundle.",
				},
				ExecName: "btpeer_assert_btpeer_has_expected_chameleond_release_bundle_installed",
				RecoveryActions: []string{
					"Install expected chameleond release bundle and then reboot device",
				},
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Install expected chameleond release bundle and then reboot device": {
				Docs: []string{
					"Installs/updates chameleond on the btpeer and then reboots the device.",
				},
				Dependencies: []string{
					"Install expected chameleond release bundle",
					"Reboot device",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Install expected chameleond release bundle": {
				Docs: []string{
					"Installs/updates chameleond on the btpeer with the expected chameleond bundle.",
					"The expected bundle archive is downloaded from GCS to the btpeer through the cache, extracted, and installed via make.",
				},
				ExecName:    "btpeer_install_expected_chameleond_release_bundle",
				ExecTimeout: durationpb.New(15 * time.Minute),
				RecoveryActions: []string{
					"Reboot device",
				},
			},
			"Chameleond service is running": {
				Docs: []string{
					"Checks the status of the chameleond service on the device to see if it is running.",
					"Fails if the service is not running and attempts recovery by rebooting.",
				},
				ExecName: "btpeer_assert_chameleond_service_is_running",
				RecoveryActions: []string{
					"Reboot device",
				},
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Enable initrd": {
				Docs: []string{
					"Enable initrd on the Raspberry Pi so we can add a pre-mount hook for rootfs.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:    "btpeer_enable_initrd",
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Disable initrd": {
				Docs: []string{
					"Disables use of initrd on the raspberry PI",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:    "btpeer_disable_initrd",
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Shrink rootfs": {
				Docs: []string{
					"Shrinks the device rootfs so it can be partitioned.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Device has space for B partitions",
					"Device has standard partition scheme",
					"Enable initrd",
				},
				ExecName:    "btpeer_shrink_rootfs",
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 1000},
			},
			"Device has standard partition scheme": {
				Docs: []string{
					"Verifies that the device has the default raspberry PI partitioning scheme",
					"consisting of 1 FAT32 boot partition and 1 EXT4 rootfs partition.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:   "btpeer_device_has_standard_partitions",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Device has space for B partitions": {
				Docs: []string{
					"Verifies that the device has space to add the new",
					"BOOT_B/ROOT_B partitions",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:   "btpeer_has_partition_room",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"AB Partition device": {
				Docs: []string{
					"Takes a normal-partitioned raspberry PI partitions it for AB booting.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Shrink rootfs",
					"Disable initrd",
				},
				ExecName:    "btpeer_partition_device",
				ExecTimeout: &durationpb.Duration{Seconds: 1000},
				RunControl:  RunControl_ALWAYS_RUN,
			},
			"Device is AB partitioned": {
				Docs: []string{
					"Checks that the raspberry pi is AB partitioned",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName: "btpeer_partitions_with_labels_exist",
				ExecExtraArgs: []string{
					"labels:BOOT_A,ROOT_A,BOOT_B,ROOT_B",
				},
				RecoveryActions: []string{
					"AB Partition device",
				},
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Temp Boot into A partition": {
				Docs: []string{
					"Temporarily boots into the A partition on the device so we can ",
					"verify it's ok before setting it as the permanent boot device.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName: "btpeer_temp_boot_into_partition",
				ExecExtraArgs: []string{
					"partition:BOOT_A",
				},
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Set permanent boot partition as A": {
				Docs: []string{
					"Sets boot partition A as the default boot partition to use on reboot.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName: "btpeer_set_permanent_boot_partition",
				ExecExtraArgs: []string{
					"partition:BOOT_A",
				},
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Permanently boot into A partition": {
				Docs: []string{
					"Boots using the BOOT_A boot partition and sets it as the permanent ",
					"boot partition.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Device is AB partitioned",
					"Temp Boot into A partition",
					"Set permanent boot partition as A",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Temp Boot into B partition": {
				Docs: []string{
					"Temporarily boots into the B partition on the device so we can ",
					"verify it's ok before setting it as the permanent boot device.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName: "btpeer_temp_boot_into_partition",
				ExecExtraArgs: []string{
					"partition:BOOT_B",
				},
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Set permanent boot partition as B": {
				Docs: []string{
					"Sets boot partition B as the default boot partition to use on reboot.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName: "btpeer_set_permanent_boot_partition",
				ExecExtraArgs: []string{
					"partition:BOOT_B",
				},
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Permanently boot into B partition": {
				Docs: []string{
					"Boots using the BOOT_B boot partition and sets it as the permanent ",
					"boot partition.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Device is AB partitioned",
					"Temp Boot into B partition",
					"Set permanent boot partition as B",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Download OS Image": {
				Docs: []string{
					"Downloads a the OS image to the device",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:    "btpeer_download_image",
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
			},
			"Flash B partitions": {
				Docs: []string{
					"Flashes a new OS onto the BOOT/ROOT_B partitions",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Device is AB partitioned",
				},
				ExecName:    "btpeer_provision_device",
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 1200},
			},
			"Provision OS": {
				Docs: []string{
					"Provisions a new OS",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Permanently boot into A partition",
					"Download OS Image",
					"Flash B partitions",
					"Permanently boot into B partition",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
			},
		},
	}
}
