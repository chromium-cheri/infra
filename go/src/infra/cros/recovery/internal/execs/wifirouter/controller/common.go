// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
)

const wifiRouterArtifactsGCSBasePath = "gs://chromeos-connectivity-test-artifacts/wifi_router"
const wifiRouterConfigFileGCSPath = wifiRouterArtifactsGCSBasePath + "/wifi_router_config_prod.json"

func cleanDeviceName(deviceName string) string {
	replaceRegex := regexp.MustCompile(`([^a-zA-Z0-9\-]|_)+`)
	return replaceRegex.ReplaceAllString(deviceName, "_")
}

func buildModelName(deviceType labapi.WifiRouterDeviceType, deviceName string) string {
	return fmt.Sprintf("%s[%s]", strings.TrimPrefix(deviceType.String(), "WIFI_ROUTER_DEVICE_TYPE_"), cleanDeviceName(deviceName))
}

func CleanWifiRouterFeatures(features []labapi.WifiRouterFeature) []labapi.WifiRouterFeature {
	result := removeDuplicateWifiRouterFeatures(features)
	SortWifiRouterFeaturesByName(result)
	replaceInvalidWifiRouterFeatures(result)
	return result
}

func removeDuplicateWifiRouterFeatures(features []labapi.WifiRouterFeature) []labapi.WifiRouterFeature {
	var result []labapi.WifiRouterFeature
	includedFeatures := make(map[int32]bool)
	for _, feature := range features {
		value := int32(feature.Number())
		included, ok := includedFeatures[value]
		if ok && included {
			continue
		}
		includedFeatures[value] = true
		result = append(result, feature)
	}
	return result
}

func replaceInvalidWifiRouterFeatures(features []labapi.WifiRouterFeature) {
	for i, feature := range features {
		_, ok := labapi.WifiRouterFeature_name[int32(feature)]
		if !ok {
			features[i] = labapi.WifiRouterFeature_WIFI_ROUTER_FEATURE_INVALID
		}
	}
}

// SortWifiRouterFeaturesByName sorts the list of features by their proto enum
// names. Unknown value names sorted by value at the end of the list.
func SortWifiRouterFeaturesByName(features []labapi.WifiRouterFeature) {
	sort.SliceStable(features, func(i, j int) bool {
		aValue := int32(features[i].Number())
		bValue := int32(features[j].Number())
		aName, aKnown := labapi.WifiRouterFeature_name[aValue]
		bName, bKnown := labapi.WifiRouterFeature_name[bValue]
		if aKnown && bKnown {
			return aName < bName
		}
		if !aKnown && !bKnown {
			return aValue < bValue
		}
		return aKnown && !bKnown
	})
}

// CollectCommonWifiRouterFeatures returns a new feature set that only includes
// features present in all featureSets.
func CollectCommonWifiRouterFeatures(featureSets [][]labapi.WifiRouterFeature) []labapi.WifiRouterFeature {
	if len(featureSets) == 0 {
		return nil
	}
	featuresInFirstSet := make(map[int32]bool)
	for _, feature := range featureSets[0] {
		featuresInFirstSet[int32(feature)] = true
	}
	if len(featureSets) > 0 && len(featuresInFirstSet) > 0 {
		for _, featureSet := range featureSets[1:] {
			featuresInSet := make(map[int32]bool)
			for _, feature := range featureSet {
				featuresInSet[int32(feature)] = true
			}
			for featureValue, isCommon := range featuresInFirstSet {
				if !isCommon {
					continue
				}
				_, ok := featuresInSet[featureValue]
				if !ok {
					featuresInFirstSet[featureValue] = false
				}
			}
		}
	}
	var result []labapi.WifiRouterFeature
	for featureValue, isCommon := range featuresInFirstSet {
		if isCommon {
			result = append(result, labapi.WifiRouterFeature(featureValue))
		}
	}
	return result
}

// remoteFileContentsMatch checks if the file at remoteFilePath on the remote
// host exists and that its contents match using the regex string matchRegex.
//
// Returns true if the file exists and its contents matches. Returns false
// with a nil error if the file does not exist.
func remoteFileContentsMatch(ctx context.Context, host RouterHostAccess, remoteFilePath, matchRegex string) (bool, error) {
	// Verify that the file exists.
	fileExists, err := host.FileExists(ctx, remoteFilePath)
	if err != nil {
		return false, errors.Annotate(err, "failed to check for the existence of file %q", remoteFilePath).Err()
	}
	if !fileExists {
		return false, nil
	}

	// Verify that the file contents match.
	matcher, err := regexp.Compile(matchRegex)
	if err != nil {
		return false, errors.Annotate(err, "failed to compile regex string %q", matchRegex).Err()
	}
	fileContents, err := host.CatFile(ctx, remoteFilePath)
	if err != nil {
		return false, err
	}
	return matcher.MatchString(fileContents), nil
}

// fetchWifiRouterConfig downloads the production WifiRouterConfig JSON file
// from GCS via the cache server through the router and returns its unmarshalled
// contents.
func fetchWifiRouterConfig(ctx context.Context, host RouterHostAccess) (*labapi.WifiRouterConfig, error) {
	wifiRouterConfigJSON, err := host.ReadFileFromCacheServer(ctx, 5, 30*time.Second, wifiRouterConfigFileGCSPath)
	if err != nil {
		return nil, err
	}
	config := &labapi.WifiRouterConfig{}
	if err := protojson.Unmarshal([]byte(wifiRouterConfigJSON), config); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal WifiRouterConfig from %q", wifiRouterConfigFileGCSPath).Err()
	}
	return config, nil
}
