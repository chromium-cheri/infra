// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"regexp"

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

const nvramCmd = "/bin/nvram"

// hostIsAsusWrtAP checks if the remote host is an AsusWrt AP device.
func hostIsAsusWrtAP(ctx context.Context, hostAccess tlw.Access) (bool, error) {
	nvramCmdExists, err := hostTestPath(ctx, hostAccess, "-x", nvramCmd)
	if err != nil {
		return false, errors.Annotate(err, "failed to check for the existence of the command %q", nvramCmd).Err()
	}
	if !nvramCmdExists {
		return false, nil
	}

	// Verify that the manufacturer is ASUS.
	manufacturer, err := hostRunNvramShowForKey(ctx, hostAccess, "wps_mfstring")
	if err != nil {
		return false, err
	}
	return manufacturer == "ASUSTeK Computer Inc.", nil
}

func hostRunNvramShowForKey(ctx context.Context, hostAccess tlw.Access, nvramKey string) (string, error) {
	nvramShowResult := hostAccess.Run(ctx, &tlw.RunRequest{
		Command: nvramCmd,
		Args:    []string{"show"},
	})
	if nvramShowResult.ExitCode != 0 {
		return "", errors.Reason("failed to run '%s show' on hostAccess: got non-zero exit code %d", nvramCmd, nvramShowResult.ExitCode).Err()
	}

	// Parse value of key.
	matchRegex := fmt.Sprintf("(?m)^%s=(.+)$", nvramKey)
	matcher, err := regexp.Compile(matchRegex)
	if err != nil {
		return "", errors.Annotate(err, "failed to compile regex string %q", matchRegex).Err()
	}
	valueMatch := matcher.FindStringSubmatch(nvramShowResult.Stdout)
	if valueMatch == nil {
		return "", errors.Reason("failed to parse %q from '%s show' output: %q", nvramKey, nvramCmd, nvramShowResult.Stdout).Err()
	}
	return valueMatch[1], nil
}

type AsusWrtAPController struct {
	hostAccess tlw.Access
	asusModel  string
}

func NewAsusWrtAPController(ctx context.Context, hostAccess tlw.Access) (*AsusWrtAPController, error) {
	c := &AsusWrtAPController{
		hostAccess: hostAccess,
	}
	var err error
	c.asusModel, err = hostRunNvramShowForKey(ctx, hostAccess, "wps_modelnum")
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

func (c *AsusWrtAPController) Features() []ufspb.WifiRouter_APFeature {
	features, ok := asuswrtModelToFeatures[c.asusModel]
	if !ok {
		return []ufspb.WifiRouter_APFeature{
			ufspb.WifiRouter_AP_FEATURE_UNKNOWN,
		}
	}
	return features
}
