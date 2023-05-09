// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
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
