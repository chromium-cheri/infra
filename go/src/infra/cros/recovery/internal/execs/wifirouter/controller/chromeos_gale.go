// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

type ChromeOSGaleAPController struct {
	hostAccess tlw.Access
}

func NewChromeOSGaleAPController(hostAccess tlw.Access) (*ChromeOSGaleAPController, error) {
	return &ChromeOSGaleAPController{
		hostAccess: hostAccess,
	}, nil
}

func (c *ChromeOSGaleAPController) APDeviceType() ufspb.WifiRouter_APDeviceType {
	return ufspb.WifiRouter_AP_DEVICE_TYPE_CHROMEOS_GALE
}

func (c *ChromeOSGaleAPController) Model() string {
	//TODO implement me
	panic("implement me")
}

func (c *ChromeOSGaleAPController) Features() []ufspb.WifiRouter_APFeature {
	return []ufspb.WifiRouter_APFeature{
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_A,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_B,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_G,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_N,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AC,
	}
}
