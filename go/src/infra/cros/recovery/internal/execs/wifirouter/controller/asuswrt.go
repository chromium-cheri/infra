// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"fmt"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

var asuswrtModelToFeatures = map[string][]ufspb.WifiRouter_APFeature{
	"RT-AX92U": {
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_A,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_B,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_G,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_N,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AC,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AX,
	},
	"GT-AX11000": {
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_A,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_B,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_G,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_N,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AC,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AX,
	},
	"GT-AXE11000": {
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_A,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_B,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_G,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_N,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AC,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AX,
		ufspb.WifiRouter_AP_FEATURE_IEEE_802_11_AX_E,
	},
}

type AsusWrtAPController struct {
	hostAccess tlw.Access
	asusModel  string
}

func NewAsusWrtAPController(hostAccess tlw.Access) (*AsusWrtAPController, error) {
	c := &AsusWrtAPController{
		hostAccess: hostAccess,
	}
	var err error
	c.asusModel, err = c.fetchAsusModel()
	if err != nil {
		return nil, errors.Annotate(err, "failed to fetch ASUS model from ASUSWRT AP device").Err()
	}
	return c, nil
}

func (c *AsusWrtAPController) APDeviceType() ufspb.WifiRouter_APDeviceType {
	return ufspb.WifiRouter_AP_DEVICE_TYPE_ASUSWRT
}

func (c *AsusWrtAPController) Model() string {
	return fmt.Sprintf("asuswrt/%s", c.asusModel)
}

func (c *AsusWrtAPController) fetchAsusModel() (string, error) {
	// TODO get model from device via ssh
	return "", nil
}

func (c *AsusWrtAPController) Features() []ufspb.WifiRouter_APFeature {
	features, ok := asuswrtModelToFeatures[c.asusModel]
	if !ok {
		return []ufspb.WifiRouter_APFeature{
			ufspb.WifiRouter_AP_FEATURE_UNKNOWN,
		}
	}
	return features
}
