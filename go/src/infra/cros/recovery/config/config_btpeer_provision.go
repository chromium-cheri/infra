// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"google.golang.org/protobuf/types/known/durationpb"
)

func btpeerProvisionPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Device is pingable",
			"Device is SSHable",
			"Device is AB partitioned",
			"Provision OS",
		},
		Actions: map[string]*Action{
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
			"Enable initrd": {
				Docs: []string{
					"Enable initrd on the btpeers so we can add a pre-mount hook for rootfs.",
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
					"Disables use of initrd on the btpeer.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:    "btpeer_disable_initrd",
				RunControl:  RunControl_ALWAYS_RUN,
				ExecTimeout: &durationpb.Duration{Seconds: 600},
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
			"Create new AB Partitions": {
				Docs: []string{
					"Takes a normal-partitioned raspberry PI partitions it for AB booting.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
				},
				ExecName:    "btpeer_partition_device",
				ExecTimeout: &durationpb.Duration{Seconds: 1000},
				RunControl:  RunControl_ALWAYS_RUN,
			},
			"AB Partition device": {
				Docs: []string{
					"Takes a dvice with the default partitioning scheme and re-partitions is.",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Device has space for B partitions",
					"Device has standard partition scheme",
					"Enable initrd",
					"Shrink rootfs",
					"Disable initrd",
					"Create new AB Partitions",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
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
			"Provision OS": {
				Docs: []string{
					"Provisions a new OS",
				},
				Conditions: []string{},
				Dependencies: []string{
					"Device is SSHable",
					"Temp Boot into A partition",
					"Set permanent boot partition as A",
					"Download OS Image",
					"Flash B partitions",
					"Temp Boot into B partition",
					"Set permanent boot partition as B",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
			},
		},
	}
}
