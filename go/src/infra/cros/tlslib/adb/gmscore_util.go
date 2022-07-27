// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package adb

import (
	"context"
	"fmt"

	"log"
	"reflect"
	"strings"
)

type GmsCoreBuildType string

const (
	BUILD_TYPE_UNKNOWN     GmsCoreBuildType = "unknown"
	BUILD_TYPE_PROD        GmsCoreBuildType = "prod"
	BUILD_TYPE_INTERNAL    GmsCoreBuildType = "internal"
	BUILD_TYPE_PRODLMP     GmsCoreBuildType = "prodlmp"
	BUILD_TYPE_THINGS      GmsCoreBuildType = "things"
	BUILD_TYPE_PRODMNC     GmsCoreBuildType = "prodmnc"
	BUILD_TYPE_WEARABLE    GmsCoreBuildType = "wearable"
	BUILD_TYPE_AUTO        GmsCoreBuildType = "auto"
	BUILD_TYPE_ATV         GmsCoreBuildType = "atv"
	BUILD_TYPE_PRODPIX     GmsCoreBuildType = "prodpix"
	BUILD_TYPE_PRODPI      GmsCoreBuildType = "prodpi"
	BUILD_TYPE_PRODGO      GmsCoreBuildType = "prodgo"
	BUILD_TYPE_PRODQT      GmsCoreBuildType = "prodqt"
	BUILD_TYPE_PRODNEXT    GmsCoreBuildType = "prodnext"
	BUILD_TYPE_PRODRVC     GmsCoreBuildType = "prodrvc"
	BUILD_TYPE_BSTAR       GmsCoreBuildType = "bstar"
	BUILD_TYPE_PRODGOR     GmsCoreBuildType = "prodgor"
	BUILD_TYPE_ATVR        GmsCoreBuildType = "atvr"
	BUILD_TYPE_PRODSC      GmsCoreBuildType = "prodsc"
	BUILD_TYPE_PRODGOS     GmsCoreBuildType = "prodgos"
	BUILD_TYPE_ATVS        GmsCoreBuildType = "atvs"
	BUILD_TYPE_WEARABLERVC GmsCoreBuildType = "wearablervc"
	BUILD_TYPE_AUTORVC     GmsCoreBuildType = "autorvc"
)

func ToGmsCoreBuildType(s string) (GmsCoreBuildType, error) {
	// TODO: (jonfan) Consider using a reverse lookup map to provide more type conversion safety.
	reflectType := reflect.TypeOf(BUILD_TYPE_UNKNOWN)
	reflectObj := reflect.New(reflectType)
	reflectObj.Elem().SetString(s)
	var buildType GmsCoreBuildType
	buildType = reflectObj.Elem().Interface().(GmsCoreBuildType)
	return buildType, nil
}

type GmsCoreArchitecture string

// TODO: Change all enums to be string based.
const (
	ARCH_UNKNOWN    GmsCoreArchitecture = "unknown"
	ARCH_NON_NATIVE GmsCoreArchitecture = "non-native"
	ARCH_ARMV5      GmsCoreArchitecture = "armv5"
	ARCH_ARMV7      GmsCoreArchitecture = "armv7"
	ARCH_ARM64      GmsCoreArchitecture = "arm64"
	ARCH_MIPS       GmsCoreArchitecture = "mips"
	ARCH_MIPS_64    GmsCoreArchitecture = "mips64"
	ARCH_X86        GmsCoreArchitecture = "x86"
	ARCH_X86_64     GmsCoreArchitecture = "x86-64"
)

func ToGmsCoreArchitecture(s string) (GmsCoreArchitecture, error) {
	reflectType := reflect.TypeOf(ARCH_UNKNOWN)
	reflectObj := reflect.New(reflectType)
	reflectObj.Elem().SetString(s)
	var arch GmsCoreArchitecture
	arch = reflectObj.Elem().Interface().(GmsCoreArchitecture)
	return arch, nil
}

type GmsCoreScreenDensity string

const (
	DENSITY_UNKNOWN GmsCoreScreenDensity = "unknown"
	DENSITY_ALLDPI  GmsCoreScreenDensity = "alldpi"
	DENSITY_LDPI    GmsCoreScreenDensity = "ldpi"
	DENSITY_MDPI    GmsCoreScreenDensity = "mdpi"
	DENSITY_TVDPI   GmsCoreScreenDensity = "tvdpi"
	DENSITY_HDPI    GmsCoreScreenDensity = "hdpi"
	DENSITY_XHDPI   GmsCoreScreenDensity = "xhdpi"
	DENSITY_DPI400  GmsCoreScreenDensity = "dpi400"
	DENSITY_XXHDPI  GmsCoreScreenDensity = "xxhdpi"
	DENSITY_XXXHDPI GmsCoreScreenDensity = "xxxhdpi"
)

func ToGmsCoreScreenDensity(s string) (GmsCoreScreenDensity, error) {
	reflectType := reflect.TypeOf(DENSITY_UNKNOWN)
	reflectObj := reflect.New(reflectType)
	reflectObj.Elem().SetString(s)
	var dpi GmsCoreScreenDensity
	dpi = reflectObj.Elem().Interface().(GmsCoreScreenDensity)
	return dpi, nil
}

func GetGmsCoreBuildType(ctx context.Context, sdkVersion int) (GmsCoreBuildType, error) {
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

// Constants definition
const SDK_VERSION = "ro.build.version.sdk"

var ABI = []string{"ro.product.cpu.abi", "ro.product.cpu.abi2"}

// func adbGetProperty(c *ssh.Client, serial string, propertyKey string) (string, error) {
// 	if propertyKey == "" {
// 		return "", errors.New("adbGetProperty: Property Key cannot be empty")
// 	}
// 	return runCmdOutput(c, strings.Join([]string{"adb", "-s", serial, "shell", "getprop", propertyKey}, " "))
// }

// // adbGetProperties attempts to retrieve the properties and returns the first non nil value
// func adbGetProperties(c *ssh.Client, serial string, propertyKeys []string) (string, error) {
// 	for _, pk := range propertyKeys {
// 		key, err := runCmdOutput(c, strings.Join([]string{"adb", "-s", serial, "shell", "getprop", pk}, " "))
// 		if err != nil {
// 			return "", err
// 		}
// 		if key != "" {
// 			return key, nil
// 		}
// 	}
// 	return "", nil
// }

// func getGmsCoreArchitectureStr(ctx context.Context, sshClient *ssh.Client, serial string) (GmsCoreArchitecture, error) {
// 	// Logic follows  https://source.corp.google.com/piper///depot/google3/java/com/google/wireless/qa/mobileharness/shared/android/gms/GmsCoreBuildVariantGetter.java;rcl=450222713;l=235

// 	abiStr, _ := adbGetProperties(sshClient, serial, ABI)
// 	abi := strings.Replace(strings.ToUpper(strings.Trim(abiStr, " \n")), "-", "_", -1)

// 	log.Printf("abi:  %s %s", abi, abiStr)

// 	switch abi {
// 	case "ARMEABI":
// 		return ARCH_ARMV5, nil
// 	case "ARMEABI_V7A_HARD":
// 	case "ARMEABI_V7A":
// 		return ARCH_ARMV7, nil
// 	case "ARM64_V8A":
// 		return ARCH_ARM64, nil
// 	case "X86":
// 		return ARCH_X86, nil
// 	case "X86_64":
// 		return ARCH_X86_64, nil
// 	case "MIPS":
// 		return ARCH_MIPS, nil
// 	case "MIPS64":
// 		return ARCH_MIPS_64, nil
// 	default:
// 		return ARCH_UNKNOWN, nil
// 	}
// 	return ARCH_UNKNOWN, nil
// }

func (d *Device) GetGmsCoreArchitecture(ctx context.Context) (GmsCoreArchitecture, error) {
	// Logic follows  https://source.corp.google.com/piper///depot/google3/java/com/google/wireless/qa/mobileharness/shared/android/gms/GmsCoreBuildVariantGetter.java;rcl=450222713;l=235

	abiStr, err := d.GetProps(ctx, ABI)
	if err != nil {

		return ARCH_UNKNOWN, fmt.Errorf("failed to get architecture: %v", err)

	}
	abi := strings.Replace(strings.ToUpper(strings.Trim(abiStr, " \n")), "-", "_", -1)

	log.Printf("abi:  %s %s", abi, abiStr)

	switch abi {
	case "ARMEABI":
		return ARCH_ARMV5, nil
	case "ARMEABI_V7A_HARD":
	case "ARMEABI_V7A":
		return ARCH_ARMV7, nil
	case "ARM64_V8A":
		return ARCH_ARM64, nil
	case "X86":
		return ARCH_X86, nil
	case "X86_64":
		return ARCH_X86_64, nil
	case "MIPS":
		return ARCH_MIPS, nil
	case "MIPS64":
		return ARCH_MIPS_64, nil
	default:
		return ARCH_UNKNOWN, nil
	}
	return ARCH_UNKNOWN, nil
}

// func getSDKVersion(ctx context.Context, sshClient *ssh.Client, serial string) (int, error) {
// 	sdkVersionStr, err := adbGetProperty(sshClient, serial, SDK_VERSION)
// 	if err != nil {
// 		return -1, fmt.Errorf("getSDKVersion: failed to get sdkVersion: %s", err)
// 	}

// 	sdkVersion, err := strconv.Atoi(strings.Trim(sdkVersionStr, " \n"))
// 	if err != nil {
// 		return -1, fmt.Errorf("getSDKVersion: failed to convert sdkVersion to integer: %s", sdkVersionStr)
// 	}
// 	return sdkVersion, nil
// }

// // KillADBLocalServer kills the existing ADB server over ssh if it is running.
// func KillADBServer(ctx context.Context, client *ssh.Client) error {
// 	pidofCmd := "pidof adb"
// 	output, err := runCmdOutput(client, pidofCmd)
// 	if err != nil {
// 		// process does not exist.
// 		return nil
// 	}

// 	pidStr := strings.TrimRight(string(output), "\r\n")
// 	if pidStr == "" {
// 		return nil
// 	}
// 	pid, err := strconv.Atoi(pidStr)
// 	if err != nil {
// 		return fmt.Errorf("failed to convert pid:%s to integer: %v", pidStr, err)
// 	}

// 	// soft kill adb process
// 	output, err = runCmdOutput(client, fmt.Sprintf("kill %d", pid))

// 	// poll until the adb process is gone.
// 	if err := Poll(ctx, func(ctx context.Context) error {
// 		_, err2 := runCmdOutput(client, pidofCmd)
// 		if err2 != nil {
// 			// process does not exist.
// 			return nil
// 		} else {
// 			return fmt.Errorf("pid %d is still running", pid)
// 		}

// 	}, &PollOptions{Interval: time.Second, Timeout: 15 * time.Second}); err != nil {
// 		// Hard kill adb process if previous attempts were not successful
// 		_, err = runCmdOutput(client, fmt.Sprintf("kill -SIGKILL %d", pid))
// 		if err != nil {
// 			return fmt.Errorf("failed to kill adb process %d: %v", pid, err)
// 		}
// 	}

// 	return nil
// }

// // LaunchServer installs vendor keys and relaunches the local ADB sever.
// // The server must be relaunched to load the vendor keys.
// func LaunchADBServer(ctx context.Context, client *ssh.Client) error {
// 	log.Println("Killing existing ADB server process(es)")
// 	if err := KillADBServer(ctx, client); err != nil {
// 		return fmt.Errorf("failed to kill ADB local server: %v", err)
// 	}

// 	// If using adb to connect to a phone before a CrOS login we need to create the adb home.
// 	if err := runCmd(client, "mkdir -m 755 -p /run/arc/adb/"); err != nil {
// 		return fmt.Errorf("failed to create adb home directory: %v", err)
// 	}

// 	log.Println("Starting ADB server")
// 	if err := runCmd(client, "ADB_VENDOR_KEYS=/var/lib/android_keys adb start-server"); err != nil {
// 		return fmt.Errorf("failed starting ADB local server: %v", err)
// 	}
// 	return nil
// }
