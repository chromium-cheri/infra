// // Copyright 2022 The Chromium OS Authors. All rights reserved.
// // Use of this source code is governed by a BSD-style license that can be
// // found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

// import (
// 	"context"
// 	"log"
// )

// type GmsCoreBuildType string

// const (
// 	BUILD_TYPE_UNKNOWN     GmsCoreBuildType = "unknown"
// 	BUILD_TYPE_PROD        GmsCoreBuildType = "prod"
// 	BUILD_TYPE_INTERNAL    GmsCoreBuildType = "internal"
// 	BUILD_TYPE_PRODLMP     GmsCoreBuildType = "prodlmp"
// 	BUILD_TYPE_THINGS      GmsCoreBuildType = "things"
// 	BUILD_TYPE_PRODMNC     GmsCoreBuildType = "prodmnc"
// 	BUILD_TYPE_WEARABLE    GmsCoreBuildType = "wearable"
// 	BUILD_TYPE_AUTO        GmsCoreBuildType = "auto"
// 	BUILD_TYPE_ATV         GmsCoreBuildType = "atv"
// 	BUILD_TYPE_PRODPIX     GmsCoreBuildType = "prodpix"
// 	BUILD_TYPE_PRODPI      GmsCoreBuildType = "prodpi"
// 	BUILD_TYPE_PRODGO      GmsCoreBuildType = "prodgo"
// 	BUILD_TYPE_PRODQT      GmsCoreBuildType = "prodqt"
// 	BUILD_TYPE_PRODNEXT    GmsCoreBuildType = "prodnext"
// 	BUILD_TYPE_PRODRVC     GmsCoreBuildType = "prodrvc"
// 	BUILD_TYPE_BSTAR       GmsCoreBuildType = "bstar"
// 	BUILD_TYPE_PRODGOR     GmsCoreBuildType = "prodgor"
// 	BUILD_TYPE_ATVR        GmsCoreBuildType = "atvr"
// 	BUILD_TYPE_PRODSC      GmsCoreBuildType = "prodsc"
// 	BUILD_TYPE_PRODGOS     GmsCoreBuildType = "prodgos"
// 	BUILD_TYPE_ATVS        GmsCoreBuildType = "atvs"
// 	BUILD_TYPE_WEARABLERVC GmsCoreBuildType = "wearablervc"
// 	BUILD_TYPE_AUTORVC     GmsCoreBuildType = "autorvc"
// )

// type GmsCoreArchitecture string

// // TODO: Change all enums to be string based.
// const (
// 	ARCH_UNKNOWN    GmsCoreArchitecture = "unknown"
// 	ARCH_NON_NATIVE GmsCoreArchitecture = "non-native"
// 	ARCH_ARMV5      GmsCoreArchitecture = "armv5"
// 	ARCH_ARMV7      GmsCoreArchitecture = "armv7"
// 	ARCH_ARM64      GmsCoreArchitecture = "arm64"
// 	ARCH_MIPS       GmsCoreArchitecture = "mips"
// 	ARCH_MIPS_64    GmsCoreArchitecture = "mips64"
// 	ARCH_X86        GmsCoreArchitecture = "x86"
// 	ARCH_X86_64     GmsCoreArchitecture = "x86-64"
// )

// type GmsCoreScreenDensity string

// const (
// 	DENSITY_UNKNOWN = "unknown"
// 	DENSITY_ALLDPI  = "alldpi"
// 	DENSITY_LDPI    = "ldpi"
// 	DENSITY_MDPI    = "mdpi"
// 	DENSITY_TVDPI   = "tvdpi"
// 	DENSITY_HDPI    = "hdpi"
// 	DENSITY_XHDPI   = "xhdpi"
// 	DENSITY_DPI400  = "dpi400"
// 	DENSITY_XXHDPI  = "xxhdpi"
// 	DENSITY_XXXHDPI = "xxxhdpi"
// )

// func getGmsCoreBuildType(ctx context.Context, sdkVersion int) (GmsCoreBuildType, error) {
// 	// Logic follows // https://source.corp.google.com/piper///depot/google3/java/com/google/wireless/qa/mobileharness/shared/android/gms/GmsCoreBuildVariantGetter.java;rcl=450222713;l=191
// 	log.Printf("sdkVersion %d", sdkVersion)
// 	if sdkVersion >= 31 {
// 		return BUILD_TYPE_PRODSC, nil
// 	}
// 	if sdkVersion >= 30 {
// 		return BUILD_TYPE_PRODRVC, nil
// 	}
// 	if sdkVersion >= 28 {
// 		return BUILD_TYPE_PRODPI, nil
// 	}
// 	if sdkVersion >= 23 {
// 		return BUILD_TYPE_PRODMNC, nil
// 	}
// 	if sdkVersion >= 21 {
// 		return BUILD_TYPE_PRODLMP, nil
// 	}
// 	if sdkVersion >= 9 {
// 		return BUILD_TYPE_PROD, nil
// 	}
// 	return BUILD_TYPE_UNKNOWN, nil
// }
