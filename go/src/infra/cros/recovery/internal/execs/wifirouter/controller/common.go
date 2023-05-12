// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
)

func replaceInvalidAPFeatures(features []tlw.APFeature) {
	for i, feature := range features {
		_, ok := tlw.APFeature_name[int32(feature)]
		if !ok {
			features[i] = tlw.APFeature_AP_FEATURE_INVALID
		}
	}
}

type chromeOSReleaseVersion []int

func parseChromeOSReleaseVersion(version string) (chromeOSReleaseVersion, error) {
	if version == "" {
		return nil, errors.Reason("cannot parse version from empty string").Err()
	}
	var result chromeOSReleaseVersion
	for _, segmentStr := range strings.Split(version, ".") {
		segmentInt, err := strconv.Atoi(segmentStr)
		if err != nil {
			return nil, errors.Annotate(err, "failed to parse chromeos release version %q", version).Err()
		}
		result = append(result, segmentInt)
	}
	return result, nil
}

func (v chromeOSReleaseVersion) String() string {
	var segments []string
	for _, segment := range v {
		segments = append(segments, strconv.Itoa(segment))
	}
	return strings.Join(segments, ".")
}

func isChromeOSReleaseVersionLessThan(a chromeOSReleaseVersion, b chromeOSReleaseVersion) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] == b[i] {
			continue
		}
		return a[i] < b[i]
	}
	return len(a) < len(b)
}

// remoteFileContentsMatch checks if the file at remoteFilePath on the remote
// host exists and that its contents match using the regex string matchRegex.
//
// Returns true if the file exists and its contents matches. Returns false
// with a nil error if the file does not exist.
func remoteFileContentsMatch(ctx context.Context, host ApHostAccess, remoteFilePath, matchRegex string) (bool, error) {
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
