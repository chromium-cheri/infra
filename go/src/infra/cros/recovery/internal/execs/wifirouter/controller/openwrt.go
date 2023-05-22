// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/tlw"
)

const deviceInfoFilePath = "/etc/device_info"
const buildInfoFilePath = "/etc/cros/build_info.json"
const deviceInfoMatchIfOpenWrt = "(?m)^DEVICE_MANUFACTURER='OpenWrt'$"

// hostIsOpenWrtRouter checks if the remote host is an OpenWrt router.
func hostIsOpenWrtRouter(ctx context.Context, host RouterHostAccess) (bool, error) {
	matches, err := remoteFileContentsMatch(ctx, host, deviceInfoFilePath, deviceInfoMatchIfOpenWrt)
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

type OpenWrtRouterController struct {
	log            logger.Logger
	host           RouterHostAccess
	wifiRouterHost *tlw.WifiRouterHost
	state          *tlw.OpenWrtRouterControllerState
}

func newOpenWrtRouterController(log logger.Logger, host RouterHostAccess, wifiRouterHost *tlw.WifiRouterHost, state *tlw.OpenWrtRouterControllerState) *OpenWrtRouterController {
	return &OpenWrtRouterController{
		log:            log,
		wifiRouterHost: wifiRouterHost,
		host:           host,
		state:          state,
	}
}

func (c *OpenWrtRouterController) Log() logger.Logger {
	return c.log
}

func (c *OpenWrtRouterController) WifiRouterHost() *tlw.WifiRouterHost {
	return c.wifiRouterHost
}

func (c *OpenWrtRouterController) DeviceType() labapi.WifiRouterDeviceType {
	return labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_OPENWRT
}

func (c *OpenWrtRouterController) Model() (string, error) {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return "", errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	return buildModelName(c.DeviceType(), c.state.DeviceBuildInfo.StandardBuildConfig.DeviceName), nil
}

func (c *OpenWrtRouterController) Features() ([]labapi.WifiRouterFeature, error) {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return nil, errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	return c.state.DeviceBuildInfo.RouterFeatures, nil
}

// FetchDeviceBuildInfo retrieves the build info from the router and stores
// it in the controller state.
func (c *OpenWrtRouterController) FetchDeviceBuildInfo(ctx context.Context) error {
	if c.state == nil {
		return errors.Reason("state must not be nil").Err()
	}

	// Fetch and unmarshal build info from host.
	buildInfoFileContents, err := c.host.CatFile(ctx, buildInfoFilePath)
	if err != nil {
		return err
	}
	buildInfo := &labapi.CrosOpenWrtImageBuildInfo{}
	if err := protojson.Unmarshal([]byte(buildInfoFileContents), buildInfo); err != nil {
		return errors.Annotate(err, "failed to unmarshal build info file %q from host", buildInfoFilePath).Err()
	}
	if len(buildInfo.RouterFeatures) == 0 {
		buildInfo.RouterFeatures = []labapi.WifiRouterFeature{
			labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_UNKNOWN,
		}
	}
	c.state.DeviceBuildInfo = buildInfo

	// Validate required fields.
	if buildInfo.ImageUuid == "" {
		return errors.Reason("failed to get ImageUUID from OpenWrt build info file").Err()
	}
	if buildInfo.StandardBuildConfig == nil || buildInfo.StandardBuildConfig.BuildProfile == "" {
		return errors.Reason("failed to get StandardBuildConfig.BuildProfile from OpenWrt build info file").Err()
	}
	if buildInfo.StandardBuildConfig.DeviceName == "" {
		return errors.Reason("failed to get StandardBuildConfig.DeviceName from OpenWrt build info file").Err()
	}
	return nil
}

// FetchGlobalImageConfig retrieves the global image config from GCS for this
// router and stores it in the controller state.
func (c *OpenWrtRouterController) FetchGlobalImageConfig(ctx context.Context) error {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	deviceName := c.state.DeviceBuildInfo.StandardBuildConfig.DeviceName

	// Fetch and unmarshal config from GCS.
	wifiRouterConfig, err := fetchWifiRouterConfig(ctx)
	if err != nil {
		return err
	}
	if wifiRouterConfig.Openwrt == nil {
		return errors.Reason("wifi router config missing OpenWrt configuration").Err()
	}

	// Select the config for this device.
	deviceConfig, ok := wifiRouterConfig.Openwrt[deviceName]
	if !ok || deviceConfig == nil {
		return errors.Reason("no config available for OpenWrt device %q", deviceName).Err()
	}

	// Validate required fields.
	if len(deviceConfig.Images) == 0 {
		return errors.Reason("OpenWrt device config for %q does not have any images", deviceName).Err()
	}
	for i, image := range deviceConfig.Images {
		if err := c.validateOpenWrtOSImage(image); err != nil {
			return errors.Annotate(err, "OpenWrt device config for %q has an invalid image at OpenWrtWifiRouterDeviceConfig.images[%d]", deviceName, i).Err()
		}
	}

	c.state.Config = deviceConfig
	return nil
}

func (c *OpenWrtRouterController) validateOpenWrtOSImage(image *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage) error {
	if image == nil {
		return errors.Reason("image is nil").Err()
	}
	if image.ImageUuid == "" {
		return errors.Reason("ImageUuid is empty").Err()
	}
	if image.ArchivePath == "" {
		return errors.Reason("ArchivePath is empty").Err()
	}
	if image.MinDutReleaseVersion == "" {
		return errors.Reason("MinDutReleaseVersion is empty").Err()
	}
	if _, err := cros.ParseChromeOSReleaseVersion(image.MinDutReleaseVersion); err != nil {
		return errors.Annotate(err, "MinDutReleaseVersion is invalid").Err()
	}
	return nil
}

func (c *OpenWrtRouterController) IdentifyExpectedImage(dutHostname string, dutChromeOSReleaseVersion cros.ChromeOSReleaseVersion) error {
	if c.state == nil || c.state.DeviceBuildInfo == nil || c.state.Config == nil {
		return errors.Reason("state.DeviceBuildInfo and state.Config must not be nil").Err()
	}
	// Those in the next image verification pool should use the next image when present.
	if dutHostname != "" && c.state.Config.NextImageUuid != "" {
		for _, hostname := range c.state.Config.NextImageVerificationDutPool {
			if hostname == dutHostname {
				c.state.ExpectedImageUuid = c.state.Config.NextImageUuid
				return nil
			}
		}
	}

	// Use the most recent version possible based on the minimum required
	// ChromeOS Release Version.
	var imagesByVersion map[string]*labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
	var allVersionsInConfig []cros.ChromeOSReleaseVersion
	for i, image := range c.state.Config.Images {
		version, err := cros.ParseChromeOSReleaseVersion(image.MinDutReleaseVersion)
		if err != nil {
			return errors.Annotate(err, "failed to parse chromeos release version %q from OpenWrtWifiRouterDeviceConfig.Images[%d]", image.MinDutReleaseVersion, i).Err()
		}
		imagesByVersion[version.String()] = image
		allVersionsInConfig = append(allVersionsInConfig, version)
	}
	var latestMatchingVersion cros.ChromeOSReleaseVersion
	if dutChromeOSReleaseVersion != nil {
		for _, configVersion := range allVersionsInConfig {
			if reflect.DeepEqual(configVersion, dutChromeOSReleaseVersion) || cros.IsChromeOSReleaseVersionLessThan(configVersion, dutChromeOSReleaseVersion) {
				latestMatchingVersion = configVersion
				break
			}
		}
		if latestMatchingVersion == nil {
			// ChromeOS release version is older than all images. Default to oldest.
			latestMatchingVersion = allVersionsInConfig[0]
		}
	} else {
		// Not filtering by release version, just use the image for the latest release.
		latestMatchingVersion = allVersionsInConfig[len(allVersionsInConfig)-1]
	}
	c.state.ExpectedImageUuid = imagesByVersion[latestMatchingVersion.String()].ImageUuid
	return nil
}

func (c *OpenWrtRouterController) AssertHasExpectedImage() error {
	if c.state == nil || c.state.DeviceBuildInfo == nil {
		return errors.Reason("state.DeviceBuildInfo must not be nil").Err()
	}
	if c.state.DeviceBuildInfo.ImageUuid == "" {
		return errors.Reason("device does not have an image UUID in its OpenWrt build info").Err()
	}
	if c.state.ExpectedImageUuid == "" {
		return errors.Reason("expected OpenWrt image not yet identified for device").Err()
	}
	if !strings.EqualFold(c.state.DeviceBuildInfo.ImageUuid, c.state.ExpectedImageUuid) {
		return errors.Reason("device is expected to have an OpenWrt image with UUID %q, but its installed image has %q", c.state.ExpectedImageUuid, c.state.DeviceBuildInfo.ImageUuid).Err()
	}
	return nil
}

func (c *OpenWrtRouterController) UpdateToExpectedImage(ctx context.Context) error {
	if c.state == nil || c.state.ExpectedImageUuid == "" {
		return errors.Reason("expected OpenWrt image not yet identified for device").Err()
	}
	return c.flashImage(ctx, c.state.ExpectedImageUuid)
}

func (c *OpenWrtRouterController) flashImage(ctx context.Context, imageUuid string) error {
	if c.state == nil || c.state.Config == nil {
		return errors.Reason("state.Config must not be nil").Err()
	}
	// Get the corresponding image binary from the stored archive to the device.
	var desiredImage *labapi.OpenWrtWifiRouterDeviceConfig_OpenWrtOSImage
	for _, image := range c.state.Config.Images {
		if image.ImageUuid == imageUuid {
			desiredImage = image
			break
		}
	}
	if desiredImage == nil {
		return errors.Reason("no image specified in config for uuid %q", imageUuid).Err()
	}
	remoteImageBinaryPath, err := c.copyImageToDevice(ctx, desiredImage.ArchivePath)

	// Flash the device with the new image binary.
	c.host.Run(ctx, &tlw.RunRequest{
		Command:      "sysupgrade",
		Args:         []string{remoteImageBinaryPath},
		InBackground: true,
	})
	time.Sleep(1 * time.Second) // Give it a moment to start and stop allowing ssh.
	if err := c.host.WaitUntilSSHable(ctx, 5*time.Minute, 10*time.Second); err != nil {
		return errors.Annotate(err, "failed to reconnect to OpenWrt device over ssh after flashing new image binary").Err()
	}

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

func (c *OpenWrtRouterController) copyImageToDevice(ctx context.Context, imageArchiveFilename string) (string, error) {
	//imageArchiveGCSPath := c.resolveGCSImageArchivePath(imageArchiveFilename)
	// TODO download archive
	// TODO extract archive contents
	// TODO select image binary file (*.bin)
	// TODO copy image binary file to /tmp/*.bin on router
	return "/tmp/TODO.bin", nil
}

func (c *OpenWrtRouterController) resolveGCSImageArchivePath(imageArchiveFilename string) string {
	return fmt.Sprintf("%s/%s/%s", wifiRouterArtifactsGCSBasePath, "openwrt", imageArchiveFilename)
}

func (c *OpenWrtRouterController) Reboot(ctx context.Context) error {
	return c.Reboot(ctx)
}
