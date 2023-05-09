// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/tlw"
)

const lsbReleaseFilePath = "/etc/lsb-release"

// hostIsChromeOSGaleAP checks if the remote host is a ChromeOS Gale AP device.
func hostIsChromeOSGaleAP(ctx context.Context, log logger.Logger, hostAccess tlw.Access) (bool, error) {
	lsbReleaseMatchIfGale := "(?m)^CHROMEOS_RELEASE_BOARD=gale$"
	host := newApHostAccess(log, hostAccess, "")
	matches, err := host.FileContentsMatch(ctx, lsbReleaseFilePath, lsbReleaseMatchIfGale)
	if err != nil {
		return false, errors.Annotate(err, "failed to check if remote file %q contents match %q", lsbReleaseFilePath, lsbReleaseMatchIfGale).Err()
	}
	return matches, nil
}

type ChromeOSGaleAPController struct {
	log            logger.Logger
	host           *apHostAccess
	wifiRouterHost *tlw.WifiRouterHost
}

func newChromeOSGaleAPController(log logger.Logger, hostAccess tlw.Access, wifiRouterHost *tlw.WifiRouterHost) (*ChromeOSGaleAPController, error) {
	return &ChromeOSGaleAPController{
		log:            log,
		wifiRouterHost: wifiRouterHost,
		host:           newApHostAccess(log, hostAccess, ""),
	}, nil
}

func (c *ChromeOSGaleAPController) Log() logger.Logger {
	return c.log
}

func (c *ChromeOSGaleAPController) WifiRouterHost() *tlw.WifiRouterHost {
	return c.wifiRouterHost
}

func (c *ChromeOSGaleAPController) APDeviceType() tlw.APDeviceType {
	return tlw.APDeviceType_AP_DEVICE_TYPE_CHROMEOS_GALE
}

func (c *ChromeOSGaleAPController) Model() (string, error) {
	// This matches the manually set value.
	return "gale", nil
}

func (c *ChromeOSGaleAPController) Features() ([]tlw.APFeature, error) {
	return []tlw.APFeature{
		tlw.APFeature_AP_FEATURE_IEEE_802_11_A,
		tlw.APFeature_AP_FEATURE_IEEE_802_11_B,
		tlw.APFeature_AP_FEATURE_IEEE_802_11_G,
		tlw.APFeature_AP_FEATURE_IEEE_802_11_N,
		tlw.APFeature_AP_FEATURE_IEEE_802_11_AC,
	}, nil
}

func (c *ChromeOSGaleAPController) Reboot(ctx context.Context) error {
	return c.host.Reboot(ctx)
}
