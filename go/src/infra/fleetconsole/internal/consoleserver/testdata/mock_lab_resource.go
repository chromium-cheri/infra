// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testdata

import (
	omnilab_pubsub "go.chromium.org/infra/fleetconsole/omnilab/omnilab-pubsub"
)

var MockLabResource = &omnilab_pubsub.MonitoredRecord{
	HostEntry: &omnilab_pubsub.MonitoredEntry{
		Identifier: map[string]string{
			"lab_name":     "atc",
			"test_harness": "MOBILEHARNESS",
			"hostname":     "at4-ao4.atc.google.com",
		},
		Attribute: []*omnilab_pubsub.Attribute{
			&omnilab_pubsub.Attribute{
				Name:  "os",
				Value: "Linux",
			},
			&omnilab_pubsub.Attribute{
				Name:  "host_os",
				Value: "Linux",
			},
			&omnilab_pubsub.Attribute{
				Name:  "host_os_version",
				Value: "Ubuntu 22.04.4 LTS",
			},
			&omnilab_pubsub.Attribute{
				Name:  "host_location",
				Value: "atc",
			},
			&omnilab_pubsub.Attribute{
				Name:  "lab_type",
				Value: "Satellite",
			},
			&omnilab_pubsub.Attribute{
				Name:  "harness_version",
				Value: "4.313.1",
			},
			&omnilab_pubsub.Attribute{
				Name:  "tradefed_version",
				Value: "13358221",
			},
			&omnilab_pubsub.Attribute{
				Name:  "java_version",
				Value: "21.0.6",
			},
			&omnilab_pubsub.Attribute{
				Name:  "total_mem",
				Value: "62.66GB",
			},
			&omnilab_pubsub.Attribute{
				Name:  "root_disk_space",
				Value: "455G",
			},
			&omnilab_pubsub.Attribute{
				Name:  "host_group",
				Value: "atc:ate-main",
			},
			&omnilab_pubsub.Attribute{
				Name:  "daemon_server_status",
				Value: "STOPPED",
			},
			&omnilab_pubsub.Attribute{
				Name:  "status",
				Value: "ONLINE",
			},
		},
	},
	DeviceEntry: []*omnilab_pubsub.MonitoredEntry{
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3A060DLJG00458",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "ONLINE",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "37150DLJG0001A",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "ONLINE",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3A060DLJG003ML",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "ONLINE",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3B020DLJG00109",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=34",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "ALLOCATED",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "38290DLJG001QU",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=34",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "ALLOCATED",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3A060DLJG001SU",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "OFFLINE",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "37290DLJG001S5",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "OFFLINE",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3A060DLJG003WA",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=34",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "MISSING",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3B020DLJG000VK",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "MISSING",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3A070DLJG0005J",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "husky",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "OFFLINE",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3B020DLJG00029",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "FASTBOOT",
				},
			},
		},
		&omnilab_pubsub.MonitoredEntry{
			Identifier: map[string]string{
				"device_serial": "3A060DLJG00269",
			},
			Attribute: []*omnilab_pubsub.Attribute{
				&omnilab_pubsub.Attribute{
					Name:  "run_target",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hostname",
					Value: "at4-ao4.atc.google.com",
				},
				&omnilab_pubsub.Attribute{
					Name:  "pool",
					Value: "android-test-executor",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "platinum",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "presubmit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "cts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "vts",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "asit",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "apct",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "docker",
				},
				&omnilab_pubsub.Attribute{
					Name:  "cluster",
					Value: "fuse-zip",
				},
				&omnilab_pubsub.Attribute{
					Name:  "owner",
					Value: "android-hammock",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidRealDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidFlashableDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidOnlineDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "device_type",
					Value: "AndroidDevice",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "sdk_version=36",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "model=pixel 8 pro",
				},
				&omnilab_pubsub.Attribute{
					Name:  "property",
					Value: "revision=mp1.0",
				},
				&omnilab_pubsub.Attribute{
					Name:  "hardware",
					Value: "mustang",
				},
				&omnilab_pubsub.Attribute{
					Name:  "build_type",
					Value: "userdebug",
				},
				&omnilab_pubsub.Attribute{
					Name:  "internet",
					Value: "false",
				},
				&omnilab_pubsub.Attribute{
					Name:  "brand",
					Value: "google",
				},
				&omnilab_pubsub.Attribute{
					Name:  "platform",
					Value: "ANDROID",
				},
				&omnilab_pubsub.Attribute{
					Name:  "status",
					Value: "Unavailable",
				},
			},
		},
	},
}
