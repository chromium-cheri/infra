// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

const lsbReleaseFilePath = "/etc/lsb-release"

// hostIsChromeOSGaleAP checks if the remote host is a ChromeOS Gale AP device.
func hostIsChromeOSGaleAP(ctx context.Context, hostAccess tlw.Access) (bool, error) {
	lsbReleaseMatchIfGale := "(?m)^CHROMEOS_RELEASE_BOARD=gale$"
	matches, err := hostFileContentsMatch(ctx, hostAccess, lsbReleaseFilePath, lsbReleaseMatchIfGale)
	if err != nil {
		return false, errors.Annotate(err, "failed to check if remote file %q contents match %q", lsbReleaseFilePath, lsbReleaseMatchIfGale).Err()
	}
	return matches, nil
}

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
	// This matches the manually set value.
	return "gale"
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
