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
	ufspb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

const openWrtGCSBasePath = "gs://chromeos-localmirror/distfiles/test_ap_images/openwrt"
const openWrtConfigFileGCSPath = openWrtGCSBasePath + "/config.json"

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

type OpenWrtAPController struct {
	hostAccess        tlw.Access
	deviceBuildInfo   *ufspb.OpenWrtImageBuildInfo
	globalImageConfig *ufspb.OpenWrtTestAPConfig_ImageBuildProfileConfig
}

func NewOpenWrtAPController(ctx context.Context, hostAccess tlw.Access) (*OpenWrtAPController, error) {
	c := &OpenWrtAPController{
		hostAccess: hostAccess,
	}
	var err error
	c.deviceBuildInfo, err = c.fetchDeviceBuildInfo(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "failed to fetch OpenWrt build info").Err()
	}
	c.globalImageConfig, err = c.fetchGlobalImageConfig(ctx, c.deviceBuildInfo.ImageBuildProfile)
	if err != nil {
		return nil, errors.Annotate(err, "failed to fetch global image config for OpenWrt devices for image build profile %q", c.deviceBuildInfo.ImageBuildProfile).Err()
	}
	return c, nil
}

func (c *OpenWrtAPController) APDeviceType() ufspb.WifiRouter_APDeviceType {
	return ufspb.WifiRouter_AP_DEVICE_TYPE_OPENWRT
}

func (c *OpenWrtAPController) Model() string {
	return fmt.Sprintf("openwrt/%s", c.deviceBuildInfo.ImageBuildProfile)
}

func (c *OpenWrtAPController) Features() []ufspb.WifiRouter_APFeature {
	return c.deviceBuildInfo.ApFeatures
}

func (c *OpenWrtAPController) fetchDeviceBuildInfo(ctx context.Context) (*ufspb.OpenWrtImageBuildInfo, error) {
	// Fetch and unmarshal build info from host.
	buildInfoFileContents, err := hostCatFile(ctx, c.hostAccess, buildInfoFilePath)
	if err != nil {
		return nil, err
	}
	buildInfo := &ufspb.OpenWrtImageBuildInfo{}
	if err := json.Unmarshal([]byte(buildInfoFileContents), buildInfo); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal build info file %q from host", buildInfoFilePath).Err()
	}
	replaceInvalidAPFeatures(buildInfo.ApFeatures)

	// Validate required fields.
	if buildInfo.ImageUuid == "" {
		return nil, errors.Reason("failed to get ImageUUID from OpenWrt build info file").Err()
	}
	if buildInfo.ImageBuildProfile == "" {
		return nil, errors.Reason("failed to get ImageBuildProfile from OpenWrt build info file").Err()
	}
	if len(buildInfo.ApFeatures) == 0 {
		return nil, errors.Reason("failed to get Image UUID from OpenWrt build info file").Err()
	}
	return buildInfo, nil
}

func (c *OpenWrtAPController) fetchGlobalImageConfig(ctx context.Context, imageBuildProfile string) (*ufspb.OpenWrtTestAPConfig_ImageBuildProfileConfig, error) {
	// Fetch and unmarshal config from GCS.
	// TODO get file from openWrtConfigFileGCSPath
	configJson := "TODO"
	config := &ufspb.OpenWrtTestAPConfig{}
	if err := json.Unmarshal([]byte(configJson), config); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal OpenWrtTestAPConfig from %q", openWrtConfigFileGCSPath).Err()
	}

	// Select the config for this build profile.
	if config.ImageBuildProfileToConfig == nil {
		return nil, errors.Reason("config missing ImageBuildProfileToConfig map").Err()
	}
	buildProfileConfig, ok := config.ImageBuildProfileToConfig[imageBuildProfile]
	if !ok {
		return nil, errors.Reason("no config available for image build profile %q", imageBuildProfile).Err()
	}

	// Validate required fields.
	if len(buildProfileConfig.UuidToImageFilename) == 0 {
		return nil, errors.Reason("config for image build profile %q does not have any images listed", imageBuildProfile).Err()
	}
	return buildProfileConfig, nil
}

func (c *OpenWrtAPController) NeedsImageUpdate(dutHostname string, dutChromeOSReleaseVersion string) (bool, error) {
	expectedImageUuid, err := c.expectedImageUuidForDut(dutHostname, dutChromeOSReleaseVersion)
	if err != nil {
		return false, errors.Annotate(err, "failed to determine expected image uuid").Err()
	}
	return expectedImageUuid != c.deviceBuildInfo.ImageUuid, nil
}

func (c *OpenWrtAPController) expectedImageUuidForDut(dutHostname string, dutChromeOSReleaseVersion string) (string, error) {
	// Those in the next image verification pool should use the next image when present.
	if c.globalImageConfig.NextImageUuid != "" {
		for _, hostname := range c.globalImageConfig.NextImageVerificationPool {
			if hostname == dutHostname {
				return c.globalImageConfig.NextImageUuid, nil
			}
		}
	}

	// Use the most recent version possible based on the minimum required
	// ChromeOS Release Version.
	if len(c.globalImageConfig.ChromeosReleaseVersionToImageUuid) == 0 {
		return "", errors.Reason("global config for image build profile %q does not have any current images", c.deviceBuildInfo.ImageBuildProfile).Err()
	}
	dutVersion, err := parseChromeOSReleaseVersion(dutChromeOSReleaseVersion)
	if err != nil {
		return "", err
	}
	var allVersionsInConfig []chromeOSReleaseVersion
	for versionStr, _ := range c.globalImageConfig.ChromeosReleaseVersionToImageUuid {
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
	return c.globalImageConfig.ChromeosReleaseVersionToImageUuid[latestMatchingVersion.String()], nil
}

func (c *OpenWrtAPController) FlashImage(ctx context.Context, imageUuid string) error {
	// Get the corresponding image binary from the stored archive to the device.
	imageArchiveFilename, ok := c.globalImageConfig.UuidToImageFilename[imageUuid]
	if !ok {
		return errors.Reason("no image specified in global config for uuid %q", imageUuid).Err()
	}
	remoteImageBinaryPath, err := c.copyImageToDevice(ctx, imageArchiveFilename)

	// Flash the device with the new image binary.
	c.hostAccess.Run(ctx, &tlw.RunRequest{
		Command: "sysupgrade",
		Args:    []string{remoteImageBinaryPath},
	})

	// TODO handle wait and reconnect

	// Update cached device build info.
	newBuildInfo, err := c.fetchDeviceBuildInfo(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to fetch build info after flashing image with uuid %q", imageUuid).Err()
	}
	c.deviceBuildInfo = newBuildInfo

	// Verify device image matches expected image.
	if c.deviceBuildInfo.ImageUuid != imageUuid {
		return errors.Annotate(err, "unexpected image uuid after flashing new image; got %q, expected %q", c.deviceBuildInfo.ImageUuid, imageUuid).Err()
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
	return fmt.Sprintf("%s/%s/%s", openWrtGCSBasePath, c.deviceBuildInfo.ImageBuildProfile, imageArchiveFilename)
}
