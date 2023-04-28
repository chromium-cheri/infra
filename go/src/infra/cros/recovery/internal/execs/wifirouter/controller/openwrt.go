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

type openWrtBuildInfo struct {
	ImageUUID           string
	ImageBuilderProfile string
	Features            []ufspb.WifiRouter_APFeature
}

type OpenWrtAPController struct {
	hostAccess tlw.Access
	buildInfo  *openWrtBuildInfo
}

func NewOpenWrtAPController(hostAccess tlw.Access) (*OpenWrtAPController, error) {
	c := &OpenWrtAPController{
		hostAccess: hostAccess,
	}
	var err error
	c.buildInfo, err = c.fetchBuildInfo()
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

func (c *OpenWrtAPController) fetchBuildInfo() (*openWrtBuildInfo, error) {
	info := &openWrtBuildInfo{}
	// TODO get and parse /etc/cros/build_info.json, save to c.cachedBuildInfo
	// TODO validate build info for required fields
	return info, nil
}
