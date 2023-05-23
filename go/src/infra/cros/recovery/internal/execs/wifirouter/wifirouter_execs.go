// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package wifirouter

import (
	"context"
	"strconv"
	"strings"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/internal/execs/wifirouter/controller"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// setStateBrokenExec sets state as BROKEN.
// Deprecated. Usage to be replaced by updatePeripheralWifiStateExec.
func setStateBrokenExec(ctx context.Context, info *execs.ExecInfo) error {
	if h, err := activeHost(info); err != nil {
		return errors.Annotate(err, "set state broken").Err()
	} else {
		h.State = tlw.WifiRouterHost_BROKEN
	}
	return nil
}

// setStateWorkingExec sets state as WORKING.
// Deprecated. Usage to be replaced by updatePeripheralWifiStateExec.
func setStateWorkingExec(ctx context.Context, info *execs.ExecInfo) error {
	if h, err := activeHost(info); err != nil {
		return errors.Annotate(err, "set state working").Err()
	} else {
		h.State = tlw.WifiRouterHost_WORKING
	}
	return nil
}

// Deprecated. Usage to be replaced by deviceTypeInListExec.
func matchWifirouterBoardAndModelExec(ctx context.Context, info *execs.ExecInfo) error {
	if wifiRouterHost, err := activeHost(info); err != nil {
		return errors.Annotate(err, "match wifirouter board and model").Err()
	} else {
		argsMap := info.GetActionArgs(ctx)
		board := argsMap.AsString(ctx, "board", "")
		model := argsMap.AsString(ctx, "model", "")
		if (board == "" || board == wifiRouterHost.GetBoard()) && (model == "" || model == wifiRouterHost.GetModel()) {
			return nil
		}
	}
	return errors.Reason("wifirouter %q board model not matching %q", info.GetActiveResource(), info.GetExecArgs()).Err()
}

func setStateExec(ctx context.Context, info *execs.ExecInfo) error {
	const stateArgName = "state"
	stateArgValue := info.GetActionArgs(ctx).AsInt(ctx, stateArgName, -1)
	if stateArgValue == -1 {
		return errors.Reason("missing required action argument %q", stateArgName).Err()
	}
	if _, ok := tlw.WifiRouterHost_State_name[int32(stateArgValue)]; !ok {
		return errors.Reason("action argument %q (%d) does not match a known state", stateArgName, stateArgValue).Err()
	}
	wifiRouterHost, err := activeHost(info)
	if err != nil {
		return err
	}
	wifiRouterHost.State = tlw.WifiRouterHost_State(stateArgValue)
	return nil
}

func updatePeripheralWifiStateExec(ctx context.Context, info *execs.ExecInfo) error {
	chromeos := info.GetChromeos()
	if chromeos == nil {
		return errors.Reason("update peripheral wifi state: chromeos is not present").Err()
	}
	routers := chromeos.GetWifiRouters()
	pws := tlw.ChromeOS_PERIPHERAL_WIFI_STATE_NOT_APPLICABLE
	if len(routers) > 0 {
		pws = tlw.ChromeOS_PERIPHERAL_WIFI_STATE_WORKING
		for _, routerHost := range chromeos.GetWifiRouters() {
			if routerHost.GetState() != tlw.WifiRouterHost_WORKING {
				pws = tlw.ChromeOS_PERIPHERAL_WIFI_STATE_BROKEN
				break
			}
		}
	}
	chromeos.PeripheralWifiState = pws
	return nil
}

// updateWifiRouterFeaturesExec updates the overall testbed WifiRouterFeatures
// to only include features that are common among all routers in the testbed.
func updateWifiRouterFeaturesExec(ctx context.Context, info *execs.ExecInfo) error {
	chromeos := info.GetChromeos()
	if chromeos == nil {
		return errors.Reason("update peripheral wifi state: chromeos is not present").Err()
	}
	if len(chromeos.WifiRouters) == 0 {
		chromeos.WifiRouterFeatures = nil
		return nil
	}
	var allRouterFeatureSets [][]labapi.WifiRouterFeature
	featuresAreUnknown := false
	anyRouterHasInvalidFeature := false
	for _, router := range chromeos.WifiRouters {
		if len(router.Features) == 0 {
			featuresAreUnknown = true
			break
		}
		for _, feature := range router.Features {
			if feature == labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_UNKNOWN {
				featuresAreUnknown = true
				break
			}
			if feature == labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_INVALID {
				anyRouterHasInvalidFeature = true
			}
		}
		if featuresAreUnknown {
			break
		}
		allRouterFeatureSets = append(allRouterFeatureSets, router.Features)
	}
	if featuresAreUnknown {
		chromeos.WifiRouterFeatures = []labapi.WifiRouterFeature{
			labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_UNKNOWN,
		}
		return nil
	}
	commonFeatures := controller.CollectCommonWifiRouterFeatures(allRouterFeatureSets)
	if len(commonFeatures) == 0 {
		chromeos.WifiRouterFeatures = []labapi.WifiRouterFeature{
			labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_INVALID,
		}
		return nil
	}
	if anyRouterHasInvalidFeature {
		hasCommonInvalidFeature := false
		for _, feature := range commonFeatures {
			if feature == labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_INVALID {
				hasCommonInvalidFeature = true
				break
			}
		}
		if !hasCommonInvalidFeature {
			commonFeatures = append(commonFeatures, labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_INVALID)
		}
	}
	controller.SortWifiRouterFeaturesByName(commonFeatures)
	chromeos.WifiRouterFeatures = commonFeatures
	return nil
}

func identifyDeviceTypeExec(ctx context.Context, info *execs.ExecInfo) error {
	host, err := activeHost(info)
	if err != nil {
		return errors.Annotate(err, "failed to get active wifi router host").Err()
	}
	log := info.NewLogger()
	deviceType, err := controller.AnalyzeDeviceType(ctx, log, info.GetAccess(), info.GetActiveResource())
	if err != nil {
		return errors.Annotate(err, "failed to analyze device type of wifirouter").Err()
	}
	host.DeviceType = deviceType
	if host.DeviceType == labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_INVALID {
		return errors.Annotate(err, "router not identified as a valid device type").Err()
	}
	log.Debugf("WifiRouter %q device type identified as %q", host.Name, host.DeviceType.String())
	return nil
}

func deviceTypeInListExec(ctx context.Context, info *execs.ExecInfo) error {
	// Parse action arg.
	const deviceTypesArgName = "device_types"
	deviceTypesArgValue := info.GetActionArgs(ctx).AsStringSlice(ctx, deviceTypesArgName, nil)
	if deviceTypesArgValue == nil {
		return errors.Reason("missing required action argument %q", deviceTypesArgName).Err()
	}
	var deviceTypes []labapi.WifiRouterDeviceType
	for i, deviceTypeIntStr := range deviceTypesArgValue {
		deviceTypeInt, err := strconv.Atoi(deviceTypeIntStr)
		if err != nil {
			errors.Annotate(err, "failed to parse action argument %q", deviceTypes)
		}
		if _, ok := labapi.WifiRouterDeviceType_name[int32(deviceTypeInt)]; !ok {
			return errors.Reason("action argument %q[%d] (%s) does not match a known device type", deviceTypesArgName, i, deviceTypeIntStr).Err()
		}
		deviceTypes = append(deviceTypes, labapi.WifiRouterDeviceType(deviceTypeInt))
	}

	// Check if host is one of the desired device types.
	host, err := activeHost(info)
	if err != nil {
		return errors.Annotate(err, "failed to get active wifi router host").Err()
	}
	for _, deviceType := range deviceTypes {
		if host.DeviceType == deviceType {
			return nil
		}
	}
	var deviceTypeNames []string
	for _, deviceType := range deviceTypes {
		deviceTypeNames = append(deviceTypeNames, deviceType.String())
	}
	return errors.Reason("wifi router type %q does match any of the desired device types [%s]", host.DeviceType.String(), strings.Join(deviceTypeNames, ",")).Err()
}

func rebootDeviceExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostAPController(ctx, info)
	if err != nil {
		return err
	}
	if err := c.Reboot(ctx); err != nil {
		return errors.Annotate(err, "failed to reboot device").Err()
	}
	return nil
}

func updateModelAndFeaturesExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostAPController(ctx, info)
	if err != nil {
		return err
	}

	model, err := c.Model()
	if err != nil {
		return errors.Annotate(err, "failed to get device model").Err()
	}
	features, err := c.Features()
	if err != nil {
		return errors.Annotate(err, "failed to get device features").Err()
	}
	features = controller.CleanWifiRouterFeatures(features)

	wifiRouterHost := c.WifiRouterHost()
	wifiRouterHost.Model = model
	wifiRouterHost.Features = features

	return nil
}

func openWrtFetchBuildInfoExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostOpenWrtAPController(ctx, info)
	if err != nil {
		return err
	}
	if err := c.FetchDeviceBuildInfo(ctx); err != nil {
		return errors.Annotate(err, "failed to fetch device build info").Err()
	}
	return nil
}

func openWrtFetchConfigExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostOpenWrtAPController(ctx, info)
	if err != nil {
		return err
	}
	if err := c.FetchGlobalImageConfig(ctx); err != nil {
		return errors.Annotate(err, "failed to fetch device build info").Err()
	}
	return nil
}

func openWrtIdentifyExpectedImageExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostOpenWrtAPController(ctx, info)
	if err != nil {
		return err
	}
	dut := info.GetDut()
	if dut == nil {
		return errors.Reason("dut is not present").Err()
	}
	provisionedInfo := info.GetDut().ProvisionedInfo
	if provisionedInfo == nil {
		return errors.Reason("Dut.ProvisionedInfo is not present").Err()
	}
	if provisionedInfo.CrosVersion == "" {
		return errors.Reason("Dut.ProvisionedInfo.CrosVersion is empty").Err()
	}
	crosReleaseVersion, err := cros.ParseReleaseVersionFromBuilderPath(provisionedInfo.CrosVersion)
	if err != nil {
		return errors.Annotate(err, "failed to parse release version from Dut.ProvisionedInfo.CrosVersion %q", provisionedInfo.CrosVersion).Err()
	}
	if err := c.IdentifyExpectedImage(dut.Name, crosReleaseVersion); err != nil {
		return errors.Annotate(err, "failed to identify expected OpenWrt OS image for device").Err()
	}
	return nil
}

func openWrtAssertHasExpectedImageExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostOpenWrtAPController(ctx, info)
	if err != nil {
		return err
	}
	return c.AssertHasExpectedImage()
}

func openWrtUpdateToExpectedImageExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostOpenWrtAPController(ctx, info)
	if err != nil {
		return err
	}
	return c.UpdateToExpectedImage(ctx)
}

func asusWrtFetchModelExec(ctx context.Context, info *execs.ExecInfo) error {
	c, err := activeHostAsusWrtAPController(ctx, info)
	if err != nil {
		return err
	}
	if err := c.FetchAsusModel(ctx); err != nil {
		return errors.Annotate(err, "failed to fetch Asus model from device").Err()
	}
	return nil
}

func init() {
	// TODO(jaredbennett): Remove these deprecated execs once prod config no longer uses them.
	execs.Register("wifirouter_state_broken", setStateBrokenExec)
	execs.Register("wifirouter_state_working", setStateWorkingExec)
	execs.Register("is_wifirouter_board_model_matching", matchWifirouterBoardAndModelExec)

	execs.Register("update_peripheral_wifi_state", updatePeripheralWifiStateExec)
	execs.Register("update_wifi_router_features", updateWifiRouterFeaturesExec)
	execs.Register("wifi_router_set_state", setStateExec)
	execs.Register("wifi_router_identify_device_type", identifyDeviceTypeExec)
	execs.Register("wifi_router_device_type_in_list", deviceTypeInListExec)
	execs.Register("wifi_router_update_model_and_features", updateModelAndFeaturesExec)
	execs.Register("wifi_router_reboot", rebootDeviceExec)

	execs.Register("wifi_router_openwrt_fetch_build_info", openWrtFetchBuildInfoExec)
	execs.Register("wifi_router_openwrt_fetch_config", openWrtFetchConfigExec)
	execs.Register("wifi_router_openwrt_identify_expected_image", openWrtIdentifyExpectedImageExec)
	execs.Register("wifi_router_openwrt_has_expected_image", openWrtAssertHasExpectedImageExec)
	execs.Register("wifi_router_openwrt_update_to_expected_image", openWrtUpdateToExpectedImageExec)

	execs.Register("wifi_router_asuswrt_fetch_model", asusWrtFetchModelExec)
}
