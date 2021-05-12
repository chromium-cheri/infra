// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlw is provides abstaract representation of future TLW which will be used by recovery.
package tlw

import (
	"go.chromium.org/chromiumos/config/go/api/test/tls"
)

// TlwAccess represent TLW level to access to the devices and inventory.
// Each device in the lab is representing as resource with name.
// For now the resource name matche to host-name but later can became different.
// Examples:
// 	Hostname: lab1-row1-rack1-device1, lab1-row1-rack1-ap1
// 	Resource Name: TestDevice256, CustomApV3.0
type TlwAccess interface {
	// Ping the device related to resource name.
	Ping(resource_name string) bool
	// Execute command on the device related to resource name.
	Run(resource_name, command string) RunResult
	// Execute command on servo related to resource name.
	// Commands will be run against servod on servo-host.
	CallServod(resource_name, command string) tls.CallServoResponse
	// Copy file to destination device from local.
	CopyFileTo(req CopyRequest) error
	// Copy file from destination device to local.
	CopyFileFrom(req CopyRequest) error
	// Copy directory to destination device from local, recursively.
	CopyDirectoryTo(req CopyRequest) error
	// Copy directory from destination device to local, recursively.
	CopyDirectoryFrom(req CopyRequest) error
	// Manage power supply for requested.
	SetDutPowerSupply(resource_name string, state tls.SetDutPowerSupplyRequest_State) tls.SetDutPowerSupplyResponse
	// Provide list of resources names related to scheduled unit.
	// All test and task scheduling against the scheduling_unit which can link to 1 or more resources.
	ListSchedulingUnitToResources(scheduling_unit string) ([]string, error)
	// Get DUT info per requested resource name from inventory.
	GetDut(resource_name string) tls.Dut
	// Update DUT info into inventory.
	UpdateDut(dut tls.Dut) error
}

// RunResult represents result of executed command.
type RunResult struct {
	// Command executed on the resource.
	Command string
	// Exit code return.
	// Eg: 0 - everuthing is good
	// 	   1 - executed stop with error code `1`
	//     15 - timeout of execution
	ExitCode int
	// Standard output
	StdOut string
	// Standard error output
	StdErr string
}

// CopyRequest represent data to perform copy data from/to resource.
type CopyRequest struct {
	// Resource name
	Resource string
	// Path to source file or directory.
	PathSource string
	// Path to destination file or directory.
	PathDestination string
}
