// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"strings"

	_ "gopkg.in/yaml.v2"
	"howett.net/plist"

	cipd "go.chromium.org/luci/cipd/client/cipd/local"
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

// defaultExcludePrefixes excludes parts of Xcode.app that are not necessary for
// any of our purposes. Specifically, it excludes unused platforms like
// AppleTVOS and WatchOS, documentation, and anything related to Swift.
var defaultExcludePrefixes = []string{
	"Contents/Applications",
	"Contents/Developer/Platforms/AppleTVOS.platform",
	"Contents/Developer/Platforms/AppleTVSimulator.platform",
	"Contents/Developer/Platforms/WatchOS.platform",
	"Contents/Developer/Platforms/WatchSimulator.platform",
	// Excludes both .../swift/ and .../swift_static/.
	"Contents/Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/swift",
}

// macExcludePrefixes excludes parts of Xcode.app not required for building
// Chrome on Mac OS.
var macExcludePrefixes = []string{
	"Contents/Developer/Platforms/iPhoneOS.platform/Developer/Library/CoreSimulator",
}

// Packages defines the list of files in each of the CIPD packages.
type Packages struct {
	macPackage cipd.PackageDef
	iosPackage cipd.PackageDef
}

func isExcluded(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func makePackages(xcodeAppPath string, excludeAll, excludeMac []string) (p Packages, err error) {
	absXcodeAppPath, err := filepath.Abs(xcodeAppPath)
	if err != nil {
		err = errors.Annotate(err, "Failed to create an absolute path from %s", xcodeAppPath).Err()
		return
	}
	packageDef := cipd.PackageDef{
		Root:        absXcodeAppPath,
		InstallMode: "symlink",
	}
	p.macPackage = packageDef
	p.macPackage.Package = "infra_internal/ios/xcode/mac"
	p.macPackage.Data = []cipd.PackageChunkDef{
		{VersionFile: ".xcode_versions/mac.cipd_version"},
	}

	p.iosPackage = packageDef
	p.iosPackage.Package = "infra_internal/ios/xcode/ios"
	p.iosPackage.Data = []cipd.PackageChunkDef{
		{VersionFile: ".xcode_versions/ios.cipd_version"},
	}

	err = filepath.Walk(absXcodeAppPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			if !strings.HasPrefix(path, absXcodeAppPath+"/") {
				return errors.Reason("File is not in the source folder: %s", path).Err()
			}
			relPath := path[len(absXcodeAppPath)+1:]
			if isExcluded(relPath, excludeAll) {
				return nil
			}
			if isExcluded(relPath, excludeMac) {
				p.iosPackage.Data = append(p.iosPackage.Data, cipd.PackageChunkDef{File: relPath})
			} else {
				p.macPackage.Data = append(p.macPackage.Data, cipd.PackageChunkDef{File: relPath})
			}
		}
		return nil
	})
	return
}

func packageXcode(xcodeAppPath string) error {
	// Plan:
	// - Get the list of all files in the Xcode.app folder
	// - Split it into disjoint subsets for mac, ios, and iostest
	// - Create package definition files with the corresponding lists of files
	//   - See https://godoc.org/go.chromium.org/luci/cipd/client/cipd/local#PackageDef
	//    (source: https://chromium.googlesource.com/infra/luci/luci-go/+/master/cipd/client/cipd/local/pkgdef.go#35)
	// - Create CIPD packages based on the definitions.

	return nil
}
