// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlw is provides abstaract representation of future TLW which will be used by recovery.
package tlw

type TWLAccess interface {
	Ping(resource_name string) bool
	Run(resource_name, command string) RunResult
	Run (Ssh to host)
	DUT - >  resource-name, command
	SERVO_host - >  resource-name, command
	Chameleon 1 - >  resource-name, command
	Run (Ssh to forward port) run servod commands
	Common only
	CopyFile (from/to)
	Resource-name, direction, file-name
	Manage RPM method(resource-name, action:on|off)
	Dut_name (rpm-device,outlet)
	AP ->
	Host-name: chromeos1-row1-rack1-host1-ap1
	Resource-name: (can be same as host name, but user cannot rely on being able to use host name directly) 
	Detect Available peripherals (devicetype)
	Return []list-of-host-name
	Get DUT info (resource-name):
	hardware features
	does DUT have a Windows license (for Parallels testing)
	Which peripherals are available (and states)
	list of peripherals may be detected in real time
	with some caching?
	Update DUT info
	DUT state
	which peripherals are available + health
	TransalateSchedulingUnitToResources `method(scheduling-unit|resource-name) []resource-name`
	For Multi-dut setup?
	
}

type RunResult struct {
	ExitCode int,
	Err []string
	Out []string
}