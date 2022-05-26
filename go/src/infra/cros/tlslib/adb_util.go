// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlslib provides the canonical implementation of a common TLS server.
package tlslib

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

// Constants definition
const SDK_VERSION = "ro.build.version.sdk"

var ABI = []string{"ro.product.cpu.abi", "ro.product.cpu.abi2"}

func adbGetProperty(c *ssh.Client, serial string, propertyKey string) (string, error) {
	if propertyKey == "" {
		return "", errors.New("adbGetProperty: Property Key cannot be empty")
	}
	return runCmdOutput(c, strings.Join([]string{"adb", "-s", serial, "shell", "getprop", propertyKey}, " "))
}

// adbGetProperties attempts to retrieve the properties and returns the first non nil value
func adbGetProperties(c *ssh.Client, serial string, propertyKeys []string) (string, error) {
	for _, pk := range propertyKeys {
		key, err := runCmdOutput(c, strings.Join([]string{"adb", "-s", serial, "shell", "getprop", pk}, " "))
		if err != nil {
			return "", err
		}
		if key != "" {
			return key, nil
		}
	}
	return "", nil
}

func getGmsCoreArchitecture(ctx context.Context, sshClient *ssh.Client, serial string) (GmsCoreArchitecture, error) {
	// Logic follows  https://source.corp.google.com/piper///depot/google3/java/com/google/wireless/qa/mobileharness/shared/android/gms/GmsCoreBuildVariantGetter.java;rcl=450222713;l=235

	abiStr, _ := adbGetProperties(sshClient, serial, ABI)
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

func getSDKVersion(ctx context.Context, sshClient *ssh.Client, serial string) (int, error) {
	sdkVersionStr, err := adbGetProperty(sshClient, serial, SDK_VERSION)
	if err != nil {
		return -1, fmt.Errorf("getSDKVersion: failed to get sdkVersion: %s", err)
	}

	sdkVersion, err := strconv.Atoi(strings.Trim(sdkVersionStr, " \n"))
	if err != nil {
		return -1, fmt.Errorf("getSDKVersion: failed to convert sdkVersion to integer: %s", sdkVersionStr)
	}
	return sdkVersion, nil
}
