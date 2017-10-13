// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	// "io"
	"os"

	"howett.net/plist"

	"go.chromium.org/luci/common/errors"
)

type versionPlist struct {
	Version string `plist:"ProductBuildVersion"`
}

// getXcodeVersion takes the location of Xcode.app folder and extracts the
// version ID.
func getXcodeVersion(versionFile string) (string, error) {
	var vp versionPlist
	r, err := os.Open(versionFile)
	if err != nil {
		return "", errors.Annotate(err, "Failed to open %s", versionFile).Err()
	}
	defer r.Close()
	decoder := plist.NewDecoder(r)
	if err = decoder.Decode(&vp); err != nil {
		return "", errors.Annotate(err, "Failed to decode %s", versionFile).Err()
	}

	version := vp.Version
	if version == "" {
		return "", errors.Reason("Contents/version.plist is missing ProductBuildVersion").Err()
	}
	return version, nil
}

type licenseInfoPlist struct {
	LicenseID   string `plist:"licenseID"`
	LicenseType string `plist:"licenseType"`
}

func getXcodeLicenseInfo(licenseInfoFile string) (licenseID string, licenseType string, err error) {
	var licenseInfo licenseInfoPlist
	r, err := os.Open(licenseInfoFile)
	if err != nil {
		err = errors.Annotate(err, "Failed to open %s", licenseInfoFile).Err()
		return
	}
	defer r.Close()
	decoder := plist.NewDecoder(r)
	if err = decoder.Decode(&licenseInfo); err != nil {
		err = errors.Annotate(err, "Failed to decode %s", licenseInfoFile).Err()
		return
	}
	if licenseInfo.LicenseID == "" || licenseInfo.LicenseType == "" {
		err = errors.Reason("Contents/Resources/LicenseInfo.plist is missing licenseID or licenseType").Err()
		return
	}
	return licenseInfo.LicenseID, licenseInfo.LicenseType, nil
}

func packageXcode(xcodeAppPath string) error {
	// Plan:
	// - Get the list of all files in the Xcode.app folder
	// - Split it into disjoint subsets for mac, ios, and iostest
	// - Create package definition files with the corresponding lists of files
	//   - See https://godoc.org/github.com/luci/luci-go/cipd/client/cipd/local#PackageDef
	// - Create CIPD packages based on the definitions.

	return nil
}
