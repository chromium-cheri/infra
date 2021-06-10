// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dutinfo provides help function to work with DUT info.
package dutinfo

import (
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models"
)

// ConvertDut provides convertion from USF data to local representation of Dut instance.
func ConvertDut(data *ufspb.ChromeOSDeviceData) (dut *tlw.Dut, err error) {
	return &tlw.Dut{
		Name: data.GetLabConfig().GetName(),
	}, nil
}
