// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

const deviceInfoFilePath = "/etc/device_info"
const buildInfoFilePath = "/etc/cros/build_info.json"

// hostIsOpenWrtAP checks if the remote host is an OpenWrt AP device.
func hostIsOpenWrtAP(ctx context.Context, hostAccess tlw.Access) (bool, error) {
	deviceInfoMatchIfOpenWrt := "(?m)^DEVICE_MANUFACTURER='OpenWrt'$"
	matches, err := hostFileContentsMatch(ctx, hostAccess, deviceInfoFilePath, deviceInfoMatchIfOpenWrt)
	if err != nil {
		return false, errors.Annotate(err, "failed to check if remote file %q contents match %q", deviceInfoFilePath, deviceInfoMatchIfOpenWrt).Err()
	}
	if !matches {
		return false, nil
	}
	hasBuildInfoFile, err := hostFileExists(ctx, hostAccess, buildInfoFilePath)
	if err != nil {
		return false, err
	}
	return hasBuildInfoFile, nil
}

type openWrtBuildInfo struct {
	ImageUUID           string
	ImageBuilderProfile string
	Features            []ufspb.WifiRouter_APFeature
}

type OpenWrtAPController struct {
	hostAccess tlw.Access
	buildInfo  *openWrtBuildInfo
}

func NewOpenWrtAPController(ctx context.Context, hostAccess tlw.Access) (*OpenWrtAPController, error) {
	c := &OpenWrtAPController{
		hostAccess: hostAccess,
	}
	var err error
	c.buildInfo, err = c.fetchBuildInfo(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "failed to fetch OpenWrt build info").Err()
	}
	return c, nil
}

func (c *OpenWrtAPController) APDeviceType() ufspb.WifiRouter_APDeviceType {
	return ufspb.WifiRouter_AP_DEVICE_TYPE_OPENWRT
}

func (c *OpenWrtAPController) Model() string {
	return fmt.Sprintf("openwrt/%s", c.buildInfo.Features)
}

func (c *OpenWrtAPController) Features() []ufspb.WifiRouter_APFeature {
	return c.buildInfo.Features
}

func (c *OpenWrtAPController) fetchBuildInfo(ctx context.Context) (*openWrtBuildInfo, error) {
	info := &openWrtBuildInfo{}
	// TODO get and parse /etc/cros/build_info.json, save to c.cachedBuildInfo
	// TODO validate build info for required fields
	return info, nil
}
