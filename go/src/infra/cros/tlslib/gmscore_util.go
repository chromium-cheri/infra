// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"regexp"
)

// TODO: (jonfan) After moving to stubby grpc calls, we should also rely on the
// enums from the generated files of proto.
type GmsCoreBuildType int

const (
	BUILD_TYPE_UNKNOWN     GmsCoreBuildType = 0
	BUILD_TYPE_PROD                         = 1
	BUILD_TYPE_INTERNAL                     = 2
	BUILD_TYPE_PRODLMP                      = 3
	BUILD_TYPE_THINGS                       = 4
	BUILD_TYPE_PRODMNC                      = 5
	BUILD_TYPE_WEARABLE                     = 6
	BUILD_TYPE_AUTO                         = 7
	BUILD_TYPE_ATV                          = 9
	BUILD_TYPE_PRODPIX                      = 10
	BUILD_TYPE_PRODPI                       = 11
	BUILD_TYPE_PRODGO                       = 12
	BUILD_TYPE_PRODQT                       = 13
	BUILD_TYPE_PRODNEXT                     = 15
	BUILD_TYPE_PRODRVC                      = 16
	BUILD_TYPE_BSTAR                        = 17
	BUILD_TYPE_PRODGOR                      = 18
	BUILD_TYPE_ATVR                         = 19
	BUILD_TYPE_PRODSC                       = 20
	BUILD_TYPE_PRODGOS                      = 21
	BUILD_TYPE_ATVS                         = 22
	BUILD_TYPE_WEARABLERVC                  = 23
	BUILD_TYPE_AUTORVC                      = 24
)

type GmsCoreArchitecture int

const (
	ARCH_UNKNOWN    GmsCoreArchitecture = 0
	ARCH_NON_NATIVE                     = 1
	ARCH_ARMV5                          = 2
	ARCH_ARMV7                          = 4
	ARCH_ARM64                          = 5
	ARCH_MIPS                           = 6
	ARCH_MIPS_64                        = 7
	ARCH_X86                            = 8
	ARCH_X86_64                         = 9
)

type GmsCoreScreenDensity int

const (
	DENSITY_UNKNOWN = 0
	DENSITY_ALLDPI  = 1
	DENSITY_LDPI    = 2
	DENSITY_MDPI    = 3
	DENSITY_TVDPI   = 4
	DENSITY_HDPI    = 5
	DENSITY_XHDPI   = 7
	DENSITY_DPI400  = 8
	DENSITY_XXHDPI  = 9
	DENSITY_XXXHDPI = 10
)

func getChannelVersion(ctx context.Context, channel string) (string, error) {
	// TODO: (jonfan): Replace with VersionMetadataService stubby grpc service call
	// TODO: (jonfan) support release channel lookup.
	var channelCode int
	switch channel {
	case "dogfood":
		channelCode = 1
	case "stable":
		channelCode = 4
	default:
		return "", fmt.Errorf("Unsupport channel %T", channel)
	}

	cmd := fmt.Sprintf("stubby call blade:gmscore-version-metadata  VersionMetadataService.GetChannelVersion 'channel: %d'", channelCode)
	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	log.Printf("gmscore-version-metadata:  %s", out)
	if err != nil {
		return "", err
	}
	// Extract minVersion
	r, _ := regexp.Compile(`min_version_code:\s(\d*)`)
	strs := r.FindStringSubmatch(string(out))

	log.Printf("strs %v", strs)
	return strs[1], nil
}

func getApk(ctx context.Context, minVersion string, buildType GmsCoreBuildType, arch GmsCoreArchitecture, screenDensity GmsCoreScreenDensity) (string, error) {
	args := fmt.Sprintf(`version_code: %s variant { build_type: %d architecture: %d screen_density: %d }
	`, minVersion, int(buildType), int(arch), int(screenDensity))

	cmd := fmt.Sprintf("stubby call blade:gmscore-version-metadata  VersionMetadataService.GetApk '%s'", args)
	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("getApkLocation: failed calling VersionMetadataService.GetApk: args: %s err: %w", args, err)
	}

	// Extract gfile path from output
	r, _ := regexp.Compile(`gfile_path:\s"(.*)"`)
	strArray := r.FindStringSubmatch(string(out))

	// TODO: Check for valid file path
	if len(strArray) != 2 {
		return "", fmt.Errorf("getApkLocation: failed to find gfile_path from VersionMetadataService.GetApk: %s", out)
	}
	return strArray[1], nil
}

func getGmsCoreBuildType(ctx context.Context, sdkVersion int) (GmsCoreBuildType, error) {
	// TODO: (jonfan): Replace with VersionMetadataService stubby grpc service call
	// Logic follows // https://source.corp.google.com/piper///depot/google3/java/com/google/wireless/qa/mobileharness/shared/android/gms/GmsCoreBuildVariantGetter.java;rcl=450222713;l=191
	log.Printf("sdkVersion %d", sdkVersion)
	if sdkVersion >= 31 {
		return BUILD_TYPE_PRODSC, nil
	}
	if sdkVersion >= 30 {
		return BUILD_TYPE_PRODRVC, nil
	}
	if sdkVersion >= 28 {
		return BUILD_TYPE_PRODPI, nil
	}
	if sdkVersion >= 23 {
		return BUILD_TYPE_PRODMNC, nil
	}
	if sdkVersion >= 21 {
		return BUILD_TYPE_PRODLMP, nil
	}
	if sdkVersion >= 9 {
		return BUILD_TYPE_PROD, nil
	}
	return BUILD_TYPE_UNKNOWN, nil
}
