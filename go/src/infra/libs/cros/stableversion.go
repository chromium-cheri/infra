// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"fmt"
	"strings"
)

// CrOSVersion version string data
type CrOSVersion struct {
	Release           int32
	TipBuild          int32
	BranchBuild       int32
	BranchBranchBuild int32
}

// FirmwareVersion version string data
type FirmwareVersion struct {
	// a platform can be a model or board
	Platform          string
	Release           int32
	TipBuild          int32
	BranchBuild       int32
	BranchBranchBuild int32
}

// RWFirmwareVersion firmware version string data
type RWFirmwareVersion struct {
	Company           string
	Platform          string
	TipBuild          int32
	BranchBuild       int32
	BranchBranchBuild int32
}

// ValidateCrOSVersion checks that a CrOSVersion describes
// a sensible version
func ValidateCrOSVersion(c *CrOSVersion) error {
	if c == nil {
		return fmt.Errorf("ValidateCrOSVersion: c *CrOSVersion cannot be nil")
	}
	if c.Release == 0 && c.TipBuild == 0 && c.BranchBuild == 0 && c.BranchBranchBuild == 0 {
		return fmt.Errorf("ValidateCrOSVersion: &CrOSVersion{} is not a valid version")
	}
	if c.Release < 0 {
		return fmt.Errorf("ValidateCrOSVersion: Release cannot be negative")
	}
	if c.TipBuild < 0 {
		return fmt.Errorf("ValidateCrOSVersion: TipBuild cannot be negative")
	}
	if c.BranchBuild < 0 {
		return fmt.Errorf("ValidateCrOSVersion: BranchBuild cannot be negative")
	}
	if c.BranchBranchBuild < 0 {
		return fmt.Errorf("ValidateCrOSVersion: BranchBranchBuild cannot be negative")
	}
	return nil
}

// SerializeCrOSVersion takes a CrOSVersion specification
// and produces a string in the canonical format.
func SerializeCrOSVersion(c *CrOSVersion) (string, error) {
	if err := ValidateCrOSVersion(c); err != nil {
		return "", err
	}
	return fmt.Sprintf("R%d-%d.%d.%d", c.Release, c.TipBuild, c.BranchBuild, c.BranchBranchBuild), nil
}

// ParseCrOSVersion takes a string and produces a valid CrOSVersion
func ParseCrOSVersion(s string) (*CrOSVersion, error) {
	if s == "" {
		return nil, fmt.Errorf("ParseCrOSVersion: s string cannot be empty")
	}
	var release, tip, branch, branchBranch int32
	n, err := fmt.Sscanf(s, "R%d-%d.%d.%d", &release, &tip, &branch, &branchBranch)
	if err != nil {
		return nil, err
	}
	if n != 4 {
		return nil, fmt.Errorf("ParseCrOSVersion: failed to read exactly 4 items")
	}
	out := &CrOSVersion{release, tip, branch, branchBranch}
	if err := ValidateCrOSVersion(out); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateFirmwareVersion makes sure that a FirmwareVersion does not contain
// obviously incorrect data such as an empty Platform
func ValidateFirmwareVersion(fv *FirmwareVersion) error {
	if fv == nil {
		return fmt.Errorf("ValidateFirmwareVersion: fv *FirmwareVersion cannot be nil")
	}
	if fv.Platform == "" && fv.Release == 0 && fv.TipBuild == 0 && fv.BranchBuild == 0 && fv.BranchBranchBuild == 0 {
		return fmt.Errorf("ValidateFirmwareVersion: &FirmwareVersion{} is not a valid version")
	}
	if fv.Platform == "" {
		return fmt.Errorf("ValidateFirmwareVersion: Platform cannot be empty")
	}
	if fv.Release < 0 {
		return fmt.Errorf("ValidateFirmwareVersion: Release cannot be negative")
	}
	if fv.TipBuild < 0 {
		return fmt.Errorf("ValidateFirmwareVersion: TipBuild cannot be negative")
	}
	if fv.BranchBuild < 0 {
		return fmt.Errorf("ValidateFirmwareVersion: BranchBuild cannot be negative")
	}
	if fv.BranchBranchBuild < 0 {
		return fmt.Errorf("ValidateFirmwareVersion: BranchBranchBuild cannot be negative")
	}
	return nil
}

// SerializeFirmwareVersion takes a FirmwareVersion and produces a corresponding string
func SerializeFirmwareVersion(fv *FirmwareVersion) (string, error) {
	if err := ValidateFirmwareVersion(fv); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-firmware/R%d-%d.%d.%d", fv.Platform, fv.Release, fv.TipBuild, fv.BranchBuild, fv.BranchBranchBuild), nil
}

func splitPlatformPrefix(s string) (string, string, error) {
	if s == "" {
		return "", "", fmt.Errorf("splitPlatformPrefix: s string cannot be empty")
	}
	segments := strings.SplitN(s, "/", 2)
	switch len(segments) {
	case 1:
		return "", "", fmt.Errorf("splitPlatformPrefix: string does not contain platform prefix")
	case 2:
		return segments[0], segments[1], nil
	default:
		return "", "", fmt.Errorf("splitPlatformPrefix: impossible")
	}
}

func stripFirmwareSuffix(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("stripFirmwareSuffix: s string cannot be empty")
	}
	segments := strings.SplitN(s, "-", 2)
	switch len(segments) {
	case 1:
		return "", fmt.Errorf("stripFirmwareSuffix: firmware version string must contain -firmware suffix in initial segment")
	case 2:
		if segments[1] == "firmware" {
			return segments[0], nil
		}
		return "", fmt.Errorf("stripFirmwareSuffix: firmware version string must end in -firmware not %20s", segments[1])
	default:
		return "", fmt.Errorf("stripFirmwareSuffix: impossible")
	}
}

// ParseFirmwareVersion takes a string and produces a valid FirmwareVersion
func ParseFirmwareVersion(s string) (*FirmwareVersion, error) {
	if s == "" {
		return nil, fmt.Errorf("ParseFirmwareVersion: s string cannot be empty")
	}
	platformPrefix, version, err := splitPlatformPrefix(s)
	if err != nil {
		return nil, err
	}
	platform, err := stripFirmwareSuffix(platformPrefix)
	if err != nil {
		return nil, err
	}
	c, err := ParseCrOSVersion(version)
	if err != nil {
		return nil, fmt.Errorf("ParseFirmwareVersion: %s", err)
	}
	out := &FirmwareVersion{platform, c.Release, c.TipBuild, c.BranchBuild, c.BranchBranchBuild}
	if err := ValidateFirmwareVersion(out); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateRWFirmwareVersion makes sure that a RWFirmwareVersion does not contain
// obviously incorrect data such as an empty Platform
func ValidateRWFirmwareVersion(r *RWFirmwareVersion) error {
	if r == nil {
		return fmt.Errorf("ValidateRWFirmwareVersion: fv *RWFirmwareVersion cannot be nil")
	}
	if r.Company == "" && r.Platform == "" && r.TipBuild == 0 && r.BranchBuild == 0 && r.BranchBranchBuild == 0 {
		return fmt.Errorf("ValidateRWFirmwareVersion: &RWFirmwareVersion{} is not a valid version")
	}
	if r.Company == "" {
		return fmt.Errorf("ValidateRWFirmwareVersion: Company cannot be empty")
	}
	if r.Platform == "" {
		return fmt.Errorf("ValidateRWFirmwareVersion: Platform cannot be empty")
	}
	if r.TipBuild < 0 {
		return fmt.Errorf("ValidateRWFirmwareVersion: TipBuild cannot be negative")
	}
	if r.BranchBuild < 0 {
		return fmt.Errorf("ValidateRWFirmwareVersion: BranchBuild cannot be negative")
	}
	if r.BranchBranchBuild < 0 {
		return fmt.Errorf("ValidateFirmwareVersion: BranchBranchBuild cannot be negative")
	}
	return nil
}

// splitCompanyModelPrefix splits a string on the first period
func splitCompanyModelPrefix(s string) (string, string, error) {
	if s == "" {
		return "", "", fmt.Errorf("splitCompanyModelPrefix: s string cannot be empty")
	}
	segments := strings.SplitN(s, ".", 2)
	switch len(segments) {
	case 1:
		return "", "", fmt.Errorf("splitCompanyModelPrefix: string does not contain '.'")
	case 2:
		return segments[0], segments[1], nil
	default:
		return "", "", fmt.Errorf("splitCompanyModelPrefix: impossible")
	}
}

// splitCompany divides the company from the model
func splitCompany(s string) (string, string, error) {
	if s == "" {
		return "", "", fmt.Errorf("splitCompany: s string cannot be empty")
	}
	segments := strings.SplitN(s, "_", 2)
	switch len(segments) {
	case 1:
		return "", "", fmt.Errorf("splitCompany: string does not contain '_'")
	case 2:
		return segments[0], segments[1], nil
	default:
		return "", "", fmt.Errorf("splitCompany: impossible")
	}

}

// SerializeRWFirmwareVersion takes a FirmwareVersion and produces a corresponding string
func SerializeRWFirmwareVersion(r *RWFirmwareVersion) (string, error) {
	if err := ValidateRWFirmwareVersion(r); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%s.%d.%d.%d", r.Company, r.Platform, r.TipBuild, r.BranchBuild, r.BranchBranchBuild), nil
}

// ParseRWFirmwareVersion takes a string and produces a valid RWFirmwareVersion
func ParseRWFirmwareVersion(s string) (*RWFirmwareVersion, error) {
	var tip, branch, branchBranch int32
	if s == "" {
		return nil, fmt.Errorf("ParseRWFirmwareVersion: s string cannot be empty")
	}
	companyPlatform, version, err := splitCompanyModelPrefix(s)
	if err != nil {
		return nil, err
	}
	company, platform, err := splitCompany(companyPlatform)
	if err != nil {
		return nil, err
	}
	n, err := fmt.Sscanf(version, "%d.%d.%d", &tip, &branch, &branchBranch)
	if err != nil {
		return nil, err
	}
	if n != 3 {
		return nil, fmt.Errorf("ParseRWFirmwareVersion: failed to read exactly 3 items")
	}
	out := &RWFirmwareVersion{company, platform, tip, branch, branchBranch}
	if err := ValidateRWFirmwareVersion(out); err != nil {
		return nil, err
	}
	return out, nil
}
