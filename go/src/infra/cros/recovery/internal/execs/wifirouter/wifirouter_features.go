// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package wifirouter

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// updateWifiRouterFeatures will update host.Features for all features that can be
// determined programmatically. Features that cannot be programmatically
// determined are left unchanged. The final Features set is sorted.
func updateWifiRouterFeatures(ctx context.Context, host *tlw.WifiRouterHost, hostRunner execs.Runner) error {
	// Convert feature set to a map for toggling.
	featureToggle := make(map[tlw.WifiRouterHost_Feature]bool)
	for _, feature := range host.Features {
		featureToggle[feature] = true
	}

	// Toggle OS features.
	if isLegacyRouter, err := hostIsLegacyRouter(ctx, hostRunner); err != nil {
		return errors.Annotate(err, "failed to check if host is legacy router").Err()
	} else if isLegacyRouter {
		featureToggle[tlw.WifiRouterHost_OS_LEGACY] = true
		featureToggle[tlw.WifiRouterHost_OS_OPENWRT] = false
	} else {
		featureToggle[tlw.WifiRouterHost_OS_LEGACY] = false
		if isOpenWrtRouter, err := hostIsOpenWrtRouter(ctx, hostRunner); err != nil {
			return errors.Annotate(err, "failed to check if host is OpenWrt router").Err()
		} else {
			featureToggle[tlw.WifiRouterHost_OS_OPENWRT] = isOpenWrtRouter
		}
	}

	// Toggle router/pcap if it can be determined based on hostname suffix.
	if strings.HasSuffix(host.Name, "-router") {
		featureToggle[tlw.WifiRouterHost_IS_ROUTER] = true
		featureToggle[tlw.WifiRouterHost_IS_PCAP] = false

	} else if strings.HasSuffix(host.Name, "-pcap") {
		featureToggle[tlw.WifiRouterHost_IS_ROUTER] = false
		featureToggle[tlw.WifiRouterHost_IS_PCAP] = true
	}

	// Set host features based on featureToggle.
	featureToggle[tlw.WifiRouterHost_UNKNOWN] = false
	featureSet := make([]tlw.WifiRouterHost_Feature, 0)
	for feature, isEnabled := range featureToggle {
		if isEnabled {
			featureSet = append(featureSet, feature)
		}
	}
	sort.SliceStable(featureSet, func(i int, j int) bool {
		return featureSet[i] < featureSet[j]
	})
	host.Features = featureSet
	return nil
}

// hostIsLegacyRouter determines whether the remote host is a Legacy router.
func hostIsLegacyRouter(ctx context.Context, hostRunner execs.Runner) (bool, error) {
	lsbReleasePath := "/etc/lsb-release"
	lsbReleaseMatchIfLegacy := "(?m)^CHROMEOS_RELEASE_BOARD=gale$"
	matches, err := hostFileContentsMatch(ctx, hostRunner, lsbReleasePath, lsbReleaseMatchIfLegacy)
	if err != nil {
		return false, errors.Annotate(err, fmt.Sprintf("failed to check if remote file %q contents match %q", lsbReleasePath, lsbReleaseMatchIfLegacy)).Err()
	}
	return matches, nil
}

// hostIsOpenWrtRouter determines whether the remote host is an OpenWrt router.
func hostIsOpenWrtRouter(ctx context.Context, hostRunner execs.Runner) (bool, error) {
	deviceInfoPath := "/etc/device_info"
	deviceInfoMatchIfOpenWrt := "(?m)^DEVICE_MANUFACTURER='OpenWrt'$"
	matches, err := hostFileContentsMatch(ctx, hostRunner, deviceInfoPath, deviceInfoMatchIfOpenWrt)
	if err != nil {
		return false, errors.Annotate(err, fmt.Sprintf("failed to check if remote file %q contents match %q", deviceInfoPath, deviceInfoMatchIfOpenWrt)).Err()
	}
	return matches, nil
}

func updatePeripheralWifiFeatures(testbed *tlw.Dut) {
	peripheralFeatures := make(map[tlw.Wifi_Feature]bool)
	if len(testbed.PeripheralWifiFeatures) == 0 || len(testbed.PeripheralWifiFeatures) == 1 && testbed.PeripheralWifiFeatures[0] == tlw.Wifi_UNKNOWN {
		peripheralFeatures[tlw.Wifi_UNKNOWN] = true
	} else {
		for _, feature := range testbed.PeripheralWifiFeatures {
			peripheralFeatures[feature] = true
		}
	}

	// Collect testbed peripheral features sourced from Wifi Router features
	routersWithKnownFeatures := 0
	for _, wifiRouter := range testbed.WifiRouterHosts {
		// Collect known router features.
		routerFeaturesList := wifiRouter.GetFeatures()
		if len(routerFeaturesList) == 0 || len(routerFeaturesList) == 1 && routerFeaturesList[0] == tlw.WifiRouterHost_UNKNOWN {
			continue
		}
		routersWithKnownFeatures += 1
		knownRouterFeatures := map[tlw.WifiRouterHost_Feature]bool{
			tlw.WifiRouterHost_OS_LEGACY:  false,
			tlw.WifiRouterHost_OS_OPENWRT: false,
			tlw.WifiRouterHost_IS_ROUTER:  false,
			tlw.WifiRouterHost_IS_PCAP:    false,
		}
		for _, feature := range routerFeaturesList {
			knownRouterFeatures[feature] = true
		}
		if knownRouterFeatures[tlw.WifiRouterHost_IS_ROUTER] {
			peripheralFeatures[tlw.Wifi_ROUTER] = true
			peripheralFeatures[tlw.Wifi_LEGACY_ROUTER] = knownRouterFeatures[tlw.WifiRouterHost_OS_LEGACY]
			peripheralFeatures[tlw.Wifi_OPENWRT_ROUTER] = knownRouterFeatures[tlw.WifiRouterHost_OS_OPENWRT]
		}
		if knownRouterFeatures[tlw.WifiRouterHost_IS_PCAP] {
			peripheralFeatures[tlw.Wifi_PCAP] = true
			peripheralFeatures[tlw.Wifi_LEGACY_PCAP] = knownRouterFeatures[tlw.WifiRouterHost_OS_LEGACY]
			peripheralFeatures[tlw.Wifi_OPENWRT_PCAP] = knownRouterFeatures[tlw.WifiRouterHost_OS_OPENWRT]
		}
	}
	if routersWithKnownFeatures > 0 || len(peripheralFeatures) > 1 {
		// No longer unknown since at least one other feature has been evaluated.
		peripheralFeatures[tlw.Wifi_UNKNOWN] = false
	}
	testbed.PeripheralWifiFeatures = make([]tlw.Wifi_Feature, 0)
	for feature, isEnabled := range peripheralFeatures {
		if isEnabled {
			testbed.PeripheralWifiFeatures = append(testbed.PeripheralWifiFeatures, feature)
		}
	}
	sort.SliceStable(testbed.PeripheralWifiFeatures, func(i int, j int) bool {
		return testbed.PeripheralWifiFeatures[i] < testbed.PeripheralWifiFeatures[j]
	})
}
