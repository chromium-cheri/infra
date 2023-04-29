// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"encoding/json"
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
	APFeatures          []ufspb.WifiRouter_APFeature
}

type openWrtBuildInfoJsonFormat struct {
	ImageUUID           string   `json:"IMAGE_UUID"`
	ImageBuilderProfile string   `json:"IMAGE_BUILDER_PROFILE"`
	APFeatures          []string `json:"AP_FEATURES"`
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
	return fmt.Sprintf("openwrt/%s", c.buildInfo.APFeatures)
}

func (c *OpenWrtAPController) Features() []ufspb.WifiRouter_APFeature {
	return c.buildInfo.APFeatures
}

func (c *OpenWrtAPController) fetchBuildInfo(ctx context.Context) (*openWrtBuildInfo, error) {
	// Fetch and unmarshal build info from host.
	buildInfoFileContents, err := hostCatFile(ctx, c.hostAccess, buildInfoFilePath)
	if err != nil {
		return nil, err
	}
	buildInfoJson := &openWrtBuildInfoJsonFormat{}
	if err := json.Unmarshal([]byte(buildInfoFileContents), buildInfoJson); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal build info file %q from host", buildInfoFilePath).Err()
	}
	buildInfo := &openWrtBuildInfo{
		ImageUUID:           buildInfoJson.ImageUUID,
		ImageBuilderProfile: buildInfoJson.ImageBuilderProfile,
		APFeatures:          parseAPFeatures(buildInfoJson.APFeatures),
	}

	// Validate required fields.
	if buildInfo.ImageUUID == "" {
		return nil, errors.Reason("failed to get ImageUUID from OpenWrt build info file").Err()
	}
	if buildInfo.ImageBuilderProfile == "" {
		return nil, errors.Reason("failed to get ImageBuildProfile from OpenWrt build info file").Err()
	}
	if len(buildInfo.APFeatures) == 0 {
		return nil, errors.Reason("failed to get Image UUID from OpenWrt build info file").Err()
	}
	return buildInfo, nil
}
