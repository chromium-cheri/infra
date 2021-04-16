// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/system/filesystem"
)

const IOSRuntimeKind = KindType(RuntimePackageName)

func installPackages(ctx context.Context, ref, rootPath, cipdPackagePrefix string, kind KindType, serviceAccountJSON string) error {
	cipdArgs := []string{
		"-ensure-file", "-",
		"-root", rootPath,
	}
	if serviceAccountJSON != "" {
		cipdArgs = append(cipdArgs, "-service-account-json", serviceAccountJSON)
	}
	cipdCheckArgs := append([]string{"puppet-check-updates"}, cipdArgs...)
	cipdEnsureArgs := append([]string{"ensure"}, cipdArgs...)

	ensureSpec := ""
	switch kind {
	case macKind:
		ensureSpec += cipdPackagePrefix + "/mac " + ref + "\n"
	case iosKind:
		ensureSpec += cipdPackagePrefix + "/mac " + ref + "\n" + cipdPackagePrefix + "/ios " + ref + "\n"
	case IOSRuntimeKind:
		ensureSpec += cipdPackagePrefix + "/" + RuntimePackageName + " " + ref + "\n"
	default:
		return errors.Reason("unknown package kind: %s", kind).Err()
	}

	// Check if `cipd ensure` will do something. Note: `cipd puppet-check-updates`
	// returns code 0 when `cipd ensure` has work to do, and "fails" otherwise.
	// TODO(sergeyberezin): replace this with a better option when
	// https://crbug.com/788032 is fixed.
	if err := RunWithStdin(ctx, ensureSpec, "cipd", cipdCheckArgs...); err != nil {
		if kind != macKind && kind != iosKind {
			return nil
		}
		// The rest logic ensures the Xcode is intact so it only applies to
		// iosKind or macKind.
		xcodeAppPath := rootPath
		// Sometimes Xcode cache in bots loses Contents/Developer/usr and CIPD
		// doesn't check if the package is intact. Add an additional check and
		// only return when the directory exists.
		binDirPath := filepath.Join(xcodeAppPath, "Contents", "Developer", "usr", "bin")
		if _, statErr := os.Stat(binDirPath); !os.IsNotExist(statErr) {
			return nil
		}
		logging.Warningf(ctx, "Contents/Developer/usr/bin doesn't exist in cached Xcode. Reinstalling Xcode.")
		// Remove and create an empty Xcode dir so `cipd ensure` will work to
		// download a new one.
		if removeErr := filesystem.RemoveAll(xcodeAppPath); removeErr != nil {
			return errors.Annotate(removeErr, "failed to remove corrupted Xcode package.").Err()
		}
		if err := os.MkdirAll(xcodeAppPath, 0700); err != nil {
			return errors.Annotate(err, "failed to create a folder %s", xcodeAppPath).Err()
		}
	}

	if err := RunWithStdin(ctx, ensureSpec, "cipd", cipdEnsureArgs...); err != nil {
		return errors.Annotate(err, "failed to install CIPD packages: %s", ensureSpec).Err()
	}
	// Xcode really wants its files to be user-writable (hangs mysteriously
	// otherwise). CIPD by default installs everything read-only. Update
	// permissions post-install.
	//
	// TODO(sergeyberezin): remove this once crbug.com/803158 is resolved and all
	// currently used Xcode versions are re-uploaded.
	if err := RunCommand(ctx, "chmod", "-R", "u+w", rootPath); err != nil {
		return errors.Annotate(err, "failed to update package permissions in %s", rootPath).Err()
	}
	return nil
}

func needToAcceptLicense(ctx context.Context, xcodeAppPath, acceptedLicensesFile string) bool {
	licenseInfoFile := filepath.Join(xcodeAppPath, "Contents", "Resources", "LicenseInfo.plist")

	licenseID, licenseType, err := getXcodeLicenseInfo(licenseInfoFile)
	if err != nil {
		errors.Log(ctx, err)
		return true
	}

	acceptedLicenseID, err := getXcodeAcceptedLicense(acceptedLicensesFile, licenseType)
	if err != nil {
		errors.Log(ctx, err)
		return true
	}

	// Historically all Xcode build numbers have been in the format of AANNNN, so
	// a simple string compare works.  If Xcode's build numbers change this may
	// need a more complex compare.
	if licenseID <= acceptedLicenseID {
		// Don't accept the license of older toolchain builds, this will break the
		// license of newer builds.
		return false
	}
	return true
}

func getXcodePath(ctx context.Context) string {
	path, err := RunOutput(ctx, "/usr/bin/xcode-select", "-p")
	if err != nil {
		return ""
	}
	return strings.Trim(path, " \n")
}

func setXcodePath(ctx context.Context, xcodeAppPath string) error {
	err := RunCommand(ctx, "sudo", "/usr/bin/xcode-select", "-s", xcodeAppPath)
	if err != nil {
		return errors.Annotate(err, "failed xcode-select -s %s", xcodeAppPath).Err()
	}
	return nil
}

// RunWithXcodeSelect temporarily sets the Xcode path with `sudo xcode-select
// -s` and runs a callback.
func RunWithXcodeSelect(ctx context.Context, xcodeAppPath string, f func() error) error {
	oldPath := getXcodePath(ctx)
	if oldPath != "" {
		defer setXcodePath(ctx, oldPath)
	}
	if err := setXcodePath(ctx, xcodeAppPath); err != nil {
		return err
	}
	if err := f(); err != nil {
		return err
	}
	return nil
}

func acceptLicense(ctx context.Context, xcodeAppPath string) error {
	err := RunWithXcodeSelect(ctx, xcodeAppPath, func() error {
		return RunCommand(ctx, "sudo", "/usr/bin/xcodebuild", "-license", "accept")
	})
	if err != nil {
		return errors.Annotate(err, "failed to accept new license").Err()
	}
	return nil
}

func finalizeInstall(ctx context.Context, xcodeAppPath, xcodeVersion, packageInstallerOnBots string) error {
	return RunWithXcodeSelect(ctx, xcodeAppPath, func() error {
		err := RunCommand(ctx, "sudo", "/usr/bin/xcodebuild", "-runFirstLaunch")
		if err != nil {
			return errors.Annotate(err, "failed when invoking xcodebuild -runFirstLaunch").Err()
		}
		// This command is needed to avoid a potential compile time issue.
		_, err = RunOutput(ctx, "xcrun", "simctl", "list")
		if err != nil {
			return errors.Annotate(err, "failed when invoking `xcrun simctl list`").Err()
		}
		return nil
	})
}

func enableDeveloperMode(ctx context.Context) error {
	out, err := RunOutput(ctx, "/usr/sbin/DevToolsSecurity", "-status")
	if err != nil {
		return errors.Annotate(err, "failed to run /usr/sbin/DevToolsSecurity -status").Err()
	}
	if !strings.Contains(out, "Developer mode is currently enabled.") {
		err = RunCommand(ctx, "sudo", "/usr/sbin/DevToolsSecurity", "-enable")
		if err != nil {
			return errors.Annotate(err, "failed to run sudo /usr/sbin/DevToolsSecurity -enable").Err()
		}
	}
	return nil
}

// InstallArgs are the parameters for installXcode() to keep them manageable.
type InstallArgs struct {
	xcodeVersion           string
	xcodeAppPath           string
	acceptedLicensesFile   string
	cipdPackagePrefix      string
	kind                   KindType
	serviceAccountJSON     string
	packageInstallerOnBots string
	withoutRuntime         bool
}

func installXcode(ctx context.Context, args InstallArgs) error {
	if err := os.MkdirAll(args.xcodeAppPath, 0700); err != nil {
		return errors.Annotate(err, "failed to create a folder %s", args.xcodeAppPath).Err()
	}
	if err := installPackages(ctx, args.xcodeVersion, args.xcodeAppPath, args.cipdPackagePrefix, args.kind, args.serviceAccountJSON); err != nil {
		return err
	}
	simulatorDirPath := filepath.Join(args.xcodeAppPath, XcodeIOSSimulatorRuntimeRelPath)
	_, statErr := os.Stat(simulatorDirPath)
	// Only install the default runtime when |withoutRuntime| arg doesn't appear
	// and the Xcode package installed doesn't have runtime folder (backwards
	// compatibility for former Xcode packages).
	if !args.withoutRuntime && os.IsNotExist(statErr) {
		if err := installRuntime(ctx, "", args.xcodeVersion, simulatorDirPath, args.cipdPackagePrefix, args.serviceAccountJSON); err != nil {
			return err
		}
	}
	if needToAcceptLicense(ctx, args.xcodeAppPath, args.acceptedLicensesFile) {
		if err := acceptLicense(ctx, args.xcodeAppPath); err != nil {
			return err
		}
	}
	if err := finalizeInstall(ctx, args.xcodeAppPath, args.xcodeVersion, args.packageInstallerOnBots); err != nil {
		return err
	}
	return enableDeveloperMode(ctx)
}

// Tests whether the input |ref| exists as a ref in CIPD |packagePath|.
func resolveRef(ctx context.Context, packagePath, ref, serviceAccountJSON string) (string, error) {
	resolveArgs := []string{"resolve", packagePath, "-version", ref}
	if serviceAccountJSON != "" {
		resolveArgs = append(resolveArgs, "-service-account-json", serviceAccountJSON)
	}
	err := RunCommand(ctx, "cipd", resolveArgs...)
	if err != nil {
		err = errors.Annotate(err, "Error when resolving runtime package with ref: %s", ref).Err()
		return "", err
	}
	return ref, nil
}

// Returns the best simulator runtime in CIPD with |runtimeVersion| and
// |xcodeVersion| as input:
//   * If only |xcodeVersion| is provided, only finds the default runtime coming
//     with the Xcode.
//   * If only |runtimeVersion| is provided, only finds the manually uploaded
//     runtime of the version.
//   * If both are provided, find a runtime using the following priority:
//     1. Satisfying both Xcode and runtime version,
//     2. A manually uploaded runtime of the version,
//     3. The latest uploaded runtime of the version, regardless of whether it's
//        from another Xcode or manually uploaded.
func resolveRuntimeRef(ctx context.Context, runtimeVersion, xcodeVersion, packagePath, serviceAccountJSON string) (ref string, err error) {
	if xcodeVersion != "" && runtimeVersion == "" {
		searchRef := xcodeVersion
		return resolveRef(ctx, packagePath, searchRef, serviceAccountJSON)
	}
	if xcodeVersion == "" && runtimeVersion != "" {
		return resolveRef(ctx, packagePath, runtimeVersion, serviceAccountJSON)
	}
	if xcodeVersion != "" && runtimeVersion != "" {
		searchRef := runtimeVersion + "_" + xcodeVersion
		ref, err = resolveRef(ctx, packagePath, searchRef, serviceAccountJSON)
		if ref != "" {
			return ref, nil
		}
		logging.Warningf(ctx, "Xcode default runrime (%s) doesn't exist: %s", searchRef, err.Error())

		searchRef = runtimeVersion
		logging.Warningf(ctx, "Fallback to use an uploaded with ref: %s", searchRef)
		ref, err = resolveRef(ctx, packagePath, searchRef, serviceAccountJSON)
		if ref != "" {
			return ref, nil
		}
		logging.Warningf(ctx, "Uploaded runrime (%s) doesn't exist: %s", searchRef, err.Error())

		searchRef = runtimeVersion + "_latest"
		logging.Warningf(ctx, "Fallback to use any latest uploaded runtime with ref: %s", searchRef)
		return resolveRef(ctx, packagePath, searchRef, serviceAccountJSON)
	}
	err = errors.Reason("Empty Xcode and runtime version to resolve runtime ref.").Err()
	return "", err
}

// Resolves and installs the suitable runtime to |installPath| with
// |runtimeVersion| and |xcodeVersion| as input.
func installRuntime(ctx context.Context, runtimeVersion, xcodeVersion, installPath, cipdPackagePrefix, serviceAccountJSON string) error {
	if err := os.MkdirAll(installPath, 0700); err != nil {
		return errors.Annotate(err, "failed to create a folder %s", installPath).Err()
	}

	packagePath := cipdPackagePrefix + "/" + RuntimePackageName
	ref, err := resolveRuntimeRef(ctx, runtimeVersion, xcodeVersion, packagePath, serviceAccountJSON)
	if err != nil {
		return errors.Annotate(err, "failed to resolve runtime cipd ref. Xcode version: %s, runtime version: %s", xcodeVersion, runtimeVersion).Err()
	}
	if err := installPackages(ctx, ref, installPath, cipdPackagePrefix, IOSRuntimeKind, serviceAccountJSON); err != nil {
		return err
	}
	return nil
}
