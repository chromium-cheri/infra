// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package version

import (
	"infra/cros/recovery/tlw"
	"strings"
)

// Type converts string to VersionType.
func Type(t string) tlw.VersionType {
	if t != "" {
		t = "VERSION_" + strings.ToUpper(t)

		if t, ok := tlw.VersionType_value[t]; ok {
			if vt := tlw.VersionType(t); vt != tlw.VersionType_VERSION_UNSPECIFIED {
				return vt
			}
		}
	}
	return tlw.VersionType_VERSION_CROS
}

func validate(t tlw.VersionType, deviceName string) tlw.VersionType {
	if t == tlw.VersionType_VERSION_UNSPECIFIED {
		t = tlw.VersionType_VERSION_CROS
	}
	if t == tlw.VersionType_VERSION_CROS && strings.HasSuffix(deviceName, "-tablet") {
		t = tlw.VersionType_VERSION_TABLET
	}
	return t
}

func toDeviceType(t tlw.VersionType) string {
	return t.String()[len("VERSION_"):]
}
