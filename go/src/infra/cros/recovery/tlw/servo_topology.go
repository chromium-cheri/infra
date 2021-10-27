// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlw provides an abstract representation of the TLW API which is used by recovery
package tlw

// Create and return a slice of all the servo devices in servo topology.
func (c *ServoTopology) AllDevices() []*ServoTopologyItem {
	devices := []*ServoTopologyItem{}
	devices = append(devices, c.Root)
	for _, d := range c.Children {
		devices = append(devices, d)
	}
	return devices
}
