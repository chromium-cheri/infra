// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/tlw"
)

const (
	lsbReleaseFilePath    = "/etc/lsb-release"
	lsbReleaseMatchIfGale = "(?m)^CHROMEOS_RELEASE_BOARD=gale$"
)

// hostIsChromeOSGaleRouter checks if the remote host is a ChromeOS Gale router.
func hostIsChromeOSGaleRouter(ctx context.Context, host RouterHostAccess) (bool, error) {
	matches, err := remoteFileContentsMatch(ctx, host, lsbReleaseFilePath, lsbReleaseMatchIfGale)
	if err != nil {
		return false, errors.Annotate(err, "failed to check if remote file %q contents match %q", lsbReleaseFilePath, lsbReleaseMatchIfGale).Err()
	}
	return matches, nil
}

type ChromeOSGaleRouterController struct {
	log            logger.Logger
	host           RouterHostAccess
	wifiRouterHost *tlw.WifiRouterHost
}

func newChromeOSGaleRouterController(log logger.Logger, host RouterHostAccess, wifiRouterHost *tlw.WifiRouterHost) *ChromeOSGaleRouterController {
	return &ChromeOSGaleRouterController{
		log:            log,
		wifiRouterHost: wifiRouterHost,
		host:           host,
	}
}

func (c *ChromeOSGaleRouterController) Log() logger.Logger {
	return c.log
}

func (c *ChromeOSGaleRouterController) WifiRouterHost() *tlw.WifiRouterHost {
	return c.wifiRouterHost
}

func (c *ChromeOSGaleRouterController) DeviceType() labapi.WifiRouterDeviceType {
	return labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_CHROMEOS_GALE
}

func (c *ChromeOSGaleRouterController) Model() (string, error) {
	// This matches the manually set value.
	return "gale", nil
}

func (c *ChromeOSGaleRouterController) Features() ([]labapi.WifiRouterFeature, error) {
	return []labapi.WifiRouterFeature{
		labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_IEEE_802_11_A,
		labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_IEEE_802_11_B,
		labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_IEEE_802_11_G,
		labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_IEEE_802_11_N,
		labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_IEEE_802_11_AC,
	}, nil
}

func (c *ChromeOSGaleRouterController) Reboot(ctx context.Context) error {
	return c.host.Reboot(ctx)
}
