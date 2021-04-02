// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v2"

	cipd "go.chromium.org/luci/cipd/client/cipd/builder"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// defaultExcludePrefixes excludes parts of Xcode.app that are not necessary for
// mac or ios Xcode packages. Specifically, it excludes unused platforms like
// AppleTVOS and WatchOS, documentation. It also excludes iOS simulator runtime
// dir, which will be uploaded separatedly.
var defaultExcludePrefixes = []string{
	"Contents/Applications",
	"Contents/Developer/Platforms/AppleTVOS.platform",
	"Contents/Developer/Platforms/AppleTVSimulator.platform",
	"Contents/Developer/Platforms/WatchOS.platform",
	"Contents/Developer/Platforms/WatchSimulator.platform",
	XcodeIOSSimulatorRuntimeRelPath,
}

// macExcludePrefixes excludes parts of Xcode.app not required for building
// Chrome on Mac OS.
var macExcludePrefixes = []string{
	"Contents/Developer/Platforms/iPhoneOS.platform/Library/Developer/CoreSimulator",
	"Contents/Developer/Platforms/iPhoneSimulator.platform/Developer/SDKs",
}

// Packages is the set of CIPD package definitions. The key is a convenience
// package name for direct reference.
type Packages map[string]cipd.PackageDef

// PackageSpec bundles the package name with a path to its YAML definition file.
type PackageSpec struct {
	Name     string
	YamlPath string
}

func isUnderPrefix(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		p := filepath.Join(strings.Split(prefix, "/")...)
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

func makePackage(cipd_pkg string, name string, rootPath string, cipdPackagePrefix string, includePrefixes []string, excludePrefixes []string) (packageDef cipd.PackageDef, err error) {
	packageDef = cipd.PackageDef{
		Root:             rootPath,
		InstallMode:      "copy",
		PreserveModTime:  true,
		PreserveWritable: true,
		Package:          cipdPackagePrefix + "/" + cipd_pkg,
		Data: []cipd.PackageChunkDef{
			{VersionFile: ".xcode_versions/" + cipd_pkg + ".cipd_version"},
		},
	}

	err = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.Mode().IsDir() {
			if !strings.HasPrefix(path, rootPath+string(os.PathSeparator)) {
				return errors.Reason("file is not in the source folder: %s", path).Err()
			}
			relPath := path[len(rootPath)+1:]

			if len(includePrefixes) > 0 && !isUnderPrefix(relPath, includePrefixes) {
				return nil
			}
			if isUnderPrefix(relPath, excludePrefixes) {
				return nil
			}

			packageDef.Data = append(packageDef.Data, cipd.PackageChunkDef{File: relPath})
		}
		return nil
	})
	return
}

func makeXcodePackages(xcodeAppPath string, cipdPackagePrefix string, excludeAll, excludeMac []string) (p Packages, err error) {
	absXcodeAppPath, err := filepath.Abs(xcodeAppPath)
	if err != nil {
		err = errors.Annotate(err, "failed to create an absolute path from %s", xcodeAppPath).Err()
		return
	}
	mac, err := makePackage("mac", "mac", absXcodeAppPath, cipdPackagePrefix, []string{}, append(excludeAll, excludeMac...))
	if err != nil {
		err = errors.Annotate(err, "failed to create mac cipd pakcage").Err()
	}
	ios, err := makePackage("ios", "ios", absXcodeAppPath, cipdPackagePrefix, excludeMac, excludeAll)
	if err != nil {
		err = errors.Annotate(err, "failed to create ios cipd pakcage").Err()
	}

	p = Packages{"mac": mac, "ios": ios}
	return
}

// buildCipdPackages builds and optionally uploads CIPD packages to the
// server. `buildFn` callback takes a PackageSpec for each package in `packages`
// and is expected to call `cipd pkg-build` or `cipd create` on it.
// TODO change to build 1 package.
func buildCipdPackages(packages Packages, buildFn func(PackageSpec) error) error {
	tmpDir, err := ioutil.TempDir("", "mac_toolchain_")
	if err != nil {
		return errors.Annotate(err, "cannot create a temporary folder for CIPD package configuration files in %s", os.TempDir()).Err()
	}
	defer os.RemoveAll(tmpDir)

	// Iterate deterministically (for testability).
	names := make([]string, 0, len(packages))
	for name := range packages {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		p := packages[name]
		yamlBytes, err := yaml.Marshal(p)
		if err != nil {
			return errors.Annotate(err, "failed to serialize %s.yaml", name).Err()
		}
		yamlPath := filepath.Join(tmpDir, name+".yaml")
		if err = ioutil.WriteFile(yamlPath, yamlBytes, 0600); err != nil {
			return errors.Annotate(err, "failed to write package definition file %s", yamlPath).Err()
		}
		if err = buildFn(PackageSpec{Name: p.Package, YamlPath: yamlPath}); err != nil {
			return err
		}
	}
	return nil
}

func createBuilder(ctx context.Context, tags []string, refs []string, serviceAccountJSON, outputDir string) func(PackageSpec) error {
	builder := func(p PackageSpec) error {
		args := []string{}
		if outputDir != "" {
			pkgParts := strings.Split(p.Name, "/")
			fileName := pkgParts[len(pkgParts)-1] + ".cipd"
			args = append(args, "pkg-build",
				"-out", filepath.Join(outputDir, fileName),
			)
			// Ensure outputDir exists. MkdirAll returns nil if path already exists.
			if err := os.MkdirAll(outputDir, 0777); err != nil {
				return errors.Annotate(err, "failed to create output directory %s", outputDir).Err()
			}
		} else {
			args = append(args,
				"create", "-verification-timeout", "60m",
				// "-tag", "xcode_version:"+xcodeVersion,
				// "-tag", "build_version:"+buildVersion,
				// "-ref", strings.ToLower(buildVersion), // Refs must match [a-z0-9_-]*
				// "-ref", "latest",
			)
			for _, tag := range tags {
				args = append(args, "-tag", tag)
			}
			for _, ref := range refs {
				args = append(args, "-ref", ref)
			}
		}
		args = append(args, "-pkg-def", p.YamlPath)
		if serviceAccountJSON != "" {
			args = append(args, "-service-account-json", serviceAccountJSON)
		}

		logging.Infof(ctx, "Creating a CIPD package %s", p.Name)
		logging.Debugf(ctx, "Running cipd %s", strings.Join(args, " "))
		if err := RunCommand(ctx, "cipd", args...); err != nil {
			return errors.Annotate(err, "creating a CIPD package failed.").Err()
		}
		return nil
	}
	return builder
}

// TODO add comments for input

func packageRuntime(ctx context.Context, xcodeAppPath, runtimeDir, runtimeFileName, cipdPackagePrefix, serviceAccountJSON, outputDir string) error {
	xcodeBuildVersion := ""
	if xcodeAppPath != "" {
		var err error
		_, xcodeBuildVersion, err = getXcodeVersion(filepath.Join(xcodeAppPath, "Contents", "version.plist"))
		if err != nil {
			return errors.Annotate(err, "this doesn't look like a valid Xcode.app folder: %s", xcodeAppPath).Err()
		}
	}

	// TODO should upload iOS.simruntime but not "contents"
	pkg, err := makePackage(RuntimePackageName, runtimeFileName, runtimeDir, cipdPackagePrefix, []string{runtimeFileName}, []string{})
	if err != nil {
		return errors.Annotate(err, "failed to create cipd package definition for %s/%s", runtimeDir, runtimeFileName).Err()
	}

	runtimeName, runtimeID, err := getSimulatorVersion(filepath.Join(runtimeDir, runtimeFileName, "Contents", "Info.plist"))
	if err != nil {
		return errors.Annotate(err, "failed to get simulator info from %s/%s/Contents/Info.plist", runtimeDir, runtimeFileName).Err()
	}

	tags := []string{
		"ios_runtime_version:" + runtimeName,
	}
	refs := []string{
		runtimeID + "_latest",
	}
	if xcodeBuildVersion != "" {
		xcodeBuildVersion = strings.ToLower(xcodeBuildVersion)
		tags = append(tags,
			"xcode_build_version:"+xcodeBuildVersion,
			"type:xcode_default",
		)
		refs = append(refs,
			xcodeBuildVersion,
			runtimeID+"_"+xcodeBuildVersion,
		)
	} else {
		tags = append(tags,
			"type:manually_uploaded",
		)
		refs = append(refs,
			runtimeID,
		)
	}

	buildFn := createBuilder(ctx, tags, refs, serviceAccountJSON, outputDir)

	if err = buildCipdPackages(Packages{runtimeID: pkg}, buildFn); err != nil {
		return err
	}

	fmt.Printf("\nCIPD package for simulator runtime:\n")
	fmt.Printf("  %s  %s %s\n", pkg.Package, runtimeID, xcodeBuildVersion)

	return nil
}

func packageXcode(ctx context.Context, xcodeAppPath string, cipdPackagePrefix, serviceAccountJSON, outputDir string) error {
	xcodeVersion, buildVersion, err := getXcodeVersion(filepath.Join(xcodeAppPath, "Contents", "version.plist"))
	if err != nil {
		return errors.Annotate(err, "this doesn't look like a valid Xcode.app folder: %s", xcodeAppPath).Err()
	}

	// package runtime here...
	// runtimeDir, err := filepath.Abs(filepath.Join(xcodeAppPath, XcodeIOSSimulatorRuntimeRelPath))
	// if err != nil {
	// err = errors.Annotate(err, "failed to create an absolute path by joining %s, %s", xcodeAppPath, XcodeIOSSimulatorRuntimeRelPath).Err()
	// return err
	// }
	// if err := packageSimRuntimes(ctx, strings.ToLower(buildVersion), runtimeDir, "", cipdPackagePrefix, serviceAccountJSON, outputDir); err != nil {
	// err = errors.Annotate(err, "failed to package simulator runtimes when packaging Xcode.").Err()
	// return err
	// }

	packages, err := makeXcodePackages(xcodeAppPath, cipdPackagePrefix,
		defaultExcludePrefixes, macExcludePrefixes)
	if err != nil {
		return err
	}
	tags := []string{
		"xcode_version:" + xcodeVersion,
		"build_version:" + buildVersion,
	}
	refs := []string{
		strings.ToLower(buildVersion), // Refs must match [a-z0-9_-]*
		"latest",
	}
	buildFn := createBuilder(ctx, tags, refs, serviceAccountJSON, outputDir)

	if err = buildCipdPackages(packages, buildFn); err != nil {
		return err
	}

	fmt.Printf("\nCIPD packages:\n")
	for _, p := range packages {
		fmt.Printf("  %s  %s\n", p.Package, strings.ToLower(buildVersion))
	}

	return nil
}
