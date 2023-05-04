// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
)

const openWrtGCSBasePath = "gs://chromeos-localmirror/distfiles/test_ap_images/openwrt"
const openWrtConfigFileGCSPath = openWrtGCSBasePath + "/config.json"

const deviceInfoFilePath = "/etc/device_info"
const buildInfoFilePath = "/etc/cros/build_info.json"

// hostIsOpenWrtAP checks if the remote host is an OpenWrt AP device.
func hostIsOpenWrtAP(ctx context.Context, hostAccess tlw.Access) (bool, error) {
	host := newApHostAccess(hostAccess, "")
	deviceInfoMatchIfOpenWrt := "(?m)^DEVICE_MANUFACTURER='OpenWrt'$"
	matches, err := host.FileContentsMatch(ctx, deviceInfoFilePath, deviceInfoMatchIfOpenWrt)
	if err != nil {
		return false, errors.Annotate(err, "failed to check if remote file %q contents match %q", deviceInfoFilePath, deviceInfoMatchIfOpenWrt).Err()
	}
	if !matches {
		return false, nil
	}
	hasBuildInfoFile, err := host.FileExists(ctx, buildInfoFilePath)
	if err != nil {
		return false, err
	}
	return hasBuildInfoFile, nil
}

type OpenWrtAPController struct {
	host  *apHostAccess
	state *tlw.OpenWrtAPControllerState
}

func newOpenWrtAPController(hostAccess tlw.Access, state *tlw.OpenWrtAPControllerState) *OpenWrtAPController {
	return &OpenWrtAPController{
		host:  newApHostAccess(hostAccess, ""),
		state: state,
	}
	//var err error
	//c.deviceBuildInfo, err = c.FetchDeviceBuildInfo(ctx)
	//if err != nil {
	//	return nil, errors.Annotate(err, "failed to fetch OpenWrt build info").Err()
	//}
	//c.globalImageConfig, err = c.FetchGlobalImageConfig(ctx, c.deviceBuildInfo.ImageBuildProfile)
	//if err != nil {
	//	return nil, errors.Annotate(err, "failed to fetch global image config for OpenWrt devices for image build profile %q", c.deviceBuildInfo.ImageBuildProfile).Err()
	//}
	//return c, nil
}

func (c *OpenWrtAPController) APDeviceType() tlw.APDeviceType {
	return tlw.APDeviceType_AP_DEVICE_TYPE_OPENWRT
}

func (c *OpenWrtAPController) Model() (string, error) {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return "", errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	return fmt.Sprintf("openwrt/%s", c.state.DeviceBuildInfo.ImageBuildProfile), nil
}

func (c *OpenWrtAPController) Features() ([]tlw.APFeature, error) {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return nil, errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	return c.state.DeviceBuildInfo.ApFeatures, nil
}

// FetchDeviceBuildInfo retrieves the build info from the AP device and stores
// it in the controller state.
func (c *OpenWrtAPController) FetchDeviceBuildInfo(ctx context.Context) error {
	if c.state == nil {
		return errors.Reason("state must not be nil").Err()
	}

	// Fetch and unmarshal build info from host.
	buildInfoFileContents, err := c.host.CatFile(ctx, buildInfoFilePath)
	if err != nil {
		return err
	}
	buildInfo := &tlw.OpenWrtImageBuildInfo{}
	if err := json.Unmarshal([]byte(buildInfoFileContents), buildInfo); err != nil {
		return errors.Annotate(err, "failed to unmarshal build info file %q from host", buildInfoFilePath).Err()
	}
	replaceInvalidAPFeatures(buildInfo.ApFeatures)
	c.state.DeviceBuildInfo = buildInfo

	// Validate required fields.
	if buildInfo.ImageUuid == "" {
		return errors.Reason("failed to get ImageUUID from OpenWrt build info file").Err()
	}
	if buildInfo.ImageBuildProfile == "" {
		return errors.Reason("failed to get ImageBuildProfile from OpenWrt build info file").Err()
	}
	if len(buildInfo.ApFeatures) == 0 {
		return errors.Reason("failed to get Image UUID from OpenWrt build info file").Err()
	}
	return nil
}

// FetchGlobalImageConfig retrieves the global image config from GCS for this
// AP's image build profile and stores it in the controller state.
func (c *OpenWrtAPController) FetchGlobalImageConfig(ctx context.Context) error {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	imageBuildProfile := c.state.DeviceBuildInfo.ImageBuildProfile

	// Fetch and unmarshal config from GCS.
	// TODO get file from openWrtConfigFileGCSPath
	configJson := "TODO"
	config := &tlw.OpenWrtTestAPConfig{}
	if err := json.Unmarshal([]byte(configJson), config); err != nil {
		return errors.Annotate(err, "failed to unmarshal OpenWrtTestAPConfig from %q", openWrtConfigFileGCSPath).Err()
	}

	// Select the config for this build profile.
	if config.ImageBuildProfileToConfig == nil {
		return errors.Reason("config missing ImageBuildProfileToConfig map").Err()
	}
	buildProfileConfig, ok := config.ImageBuildProfileToConfig[imageBuildProfile]
	if !ok {
		return errors.Reason("no config available for image build profile %q", imageBuildProfile).Err()
	}

	// Validate required fields.
	if len(buildProfileConfig.UuidToImageFilename) == 0 {
		return errors.Reason("config for image build profile %q does not have any images listed", imageBuildProfile).Err()
	}

	c.state.Config = buildProfileConfig
	return nil
}

func (c *OpenWrtAPController) NeedsImageUpdate(dutHostname string, dutChromeOSReleaseVersion string) (bool, error) {
	if c.state == nil || c.state.DeviceBuildInfo == nil || c.state.Config == nil {
		return false, errors.Reason("state.DeviceBuildInfo and state.Config must not be nil").Err()
	}
	expectedImageUuid, err := c.expectedImageUuidForDut(dutHostname, dutChromeOSReleaseVersion)
	if err != nil {
		return false, errors.Annotate(err, "failed to determine expected image uuid").Err()
	}
	return expectedImageUuid != c.state.DeviceBuildInfo.ImageUuid, nil
}

func (c *OpenWrtAPController) expectedImageUuidForDut(dutHostname string, dutChromeOSReleaseVersion string) (string, error) {
	if c.state == nil || c.state.DeviceBuildInfo == nil || c.state.Config == nil {
		return "", errors.Reason("state.DeviceBuildInfo and state.Config must not be nil").Err()
	}
	// Those in the next image verification pool should use the next image when present.
	if c.state.Config.NextImageUuid != "" {
		for _, hostname := range c.state.Config.NextImageVerificationPool {
			if hostname == dutHostname {
				return c.state.Config.NextImageUuid, nil
			}
		}
	}

	// Use the most recent version possible based on the minimum required
	// ChromeOS Release Version.
	if len(c.state.Config.ChromeosReleaseVersionToImageUuid) == 0 {
		return "", errors.Reason("global config for image build profile %q does not have any current images", c.state.DeviceBuildInfo.ImageBuildProfile).Err()
	}
	dutVersion, err := parseChromeOSReleaseVersion(dutChromeOSReleaseVersion)
	if err != nil {
		return "", err
	}
	var allVersionsInConfig []chromeOSReleaseVersion
	for versionStr := range c.state.Config.ChromeosReleaseVersionToImageUuid {
		version, err := parseChromeOSReleaseVersion(versionStr)
		if err != nil {
			return "", errors.Annotate(err, "failed to parse chromeos release version %q from global config", versionStr).Err()
		}
		allVersionsInConfig = append(allVersionsInConfig, version)
	}
	sort.Slice(allVersionsInConfig, func(i, j int) bool {
		return isChromeOSReleaseVersionLessThan(allVersionsInConfig[i], allVersionsInConfig[i])
	})
	var latestMatchingVersion chromeOSReleaseVersion
	for _, configVersion := range allVersionsInConfig {
		if reflect.DeepEqual(configVersion, dutVersion) || isChromeOSReleaseVersionLessThan(configVersion, dutVersion) {
			latestMatchingVersion = configVersion
			break
		}
	}
	if latestMatchingVersion == nil {
		// ChromeOS release version is older than all images. Default to oldest.
		latestMatchingVersion = allVersionsInConfig[len(allVersionsInConfig)-1]
	}
	return c.state.Config.ChromeosReleaseVersionToImageUuid[latestMatchingVersion.String()], nil
}

func (c *OpenWrtAPController) FlashImage(ctx context.Context, imageUuid string) error {
	if c.state == nil || c.state.Config == nil {
		return errors.Reason("state.Config must not be nil").Err()
	}
	// Get the corresponding image binary from the stored archive to the device.
	imageArchiveFilename, ok := c.state.Config.UuidToImageFilename[imageUuid]
	if !ok {
		return errors.Reason("no image specified in global config for uuid %q", imageUuid).Err()
	}
	remoteImageBinaryPath, err := c.copyImageToDevice(ctx, imageArchiveFilename)

	// Flash the device with the new image binary.
	c.host.Run(ctx, &tlw.RunRequest{
		Command: "sysupgrade",
		Args:    []string{remoteImageBinaryPath},
	})

	// TODO handle wait and reconnect

	// Update cached device build info.
	if err := c.FetchDeviceBuildInfo(ctx); err != nil {
		return errors.Annotate(err, "failed to fetch build info after flashing image with uuid %q", imageUuid).Err()
	}

	// Verify device image matches expected image.
	if c.state.DeviceBuildInfo.ImageUuid != imageUuid {
		return errors.Annotate(err, "unexpected image uuid after flashing new image; got %q, expected %q", c.state.DeviceBuildInfo.ImageUuid, imageUuid).Err()
	}
	return nil
}

func (c *OpenWrtAPController) copyImageToDevice(ctx context.Context, imageArchiveFilename string) (string, error) {
	//imageArchiveGCSPath := c.resolveGCSImageArchivePath(imageArchiveFilename)
	// TODO download archive
	// TODO extract archive contents
	// TODO select image binary file (*.bin)
	// TODO copy image binary file to /tmp/*.bin on AP device
	return "/tmp/TODO.bin", nil
}

func (c *OpenWrtAPController) resolveGCSImageArchivePath(imageArchiveFilename string) string {
	return fmt.Sprintf("%s/%s/%s", openWrtGCSBasePath, c.state.DeviceBuildInfo.ImageBuildProfile, imageArchiveFilename)
}

func (c *OpenWrtAPController) Reboot(ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}
