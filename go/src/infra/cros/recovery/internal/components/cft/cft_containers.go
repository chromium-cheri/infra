// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cft contains methods to work with CFT containers.
package cft

import (
	"fmt"

	"infra/cros/recovery/tlw"
)

// NetworkName generates predicable name for custom Docker network.
func NetworkName(dut *tlw.Dut) string {
	const networkPrefix = "network-%s"
	return fmt.Sprintf(networkPrefix, dut.Name)
}

// ADBName generates predicable container name for ADB container.
func ADBName(dut *tlw.Dut) string {
	const adbContainerPrefix = "adb-%s"
	return fmt.Sprintf(adbContainerPrefix, dut.Name)
}
