// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package storage

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// storageState is a description of the DUT's storage state given the type of the DUT storage.
type StorageState string

const (
	// DUT storage state cannot be determined.
	StorageStateUndefined StorageState = "UNDEFINED"
	// DUT storage state is normal.
	StorageStateNormal StorageState = "NORMAL"
	// DUT storage state is warning.
	StorageStateWarning StorageState = "WARNING"
	// DUT storage state is critical.
	StorageStateCritical StorageState = "CRITICAL"
)

// storageSmart is used to store the processed information of both storage type and storage state
// after it reads from the storage-info-common.sh file on the DUT.
//
// supported storageType : MMC, NVME, SSD
// supported storageState: storageStateUndefined, storageStateNomral, storageStateWarning, storageStateCritical
type storageSmart struct {
	StorageType  tlw.StorageType
	StorageState StorageState
}

const (
	readStorageInfoCMD = ". /usr/share/misc/storage-info-common.sh; get_storage_info"
)

// ParseStorageInfo reads the storage info from SMART.
// The info will be located as collection of lines
func ReadStorageSmart(ctx context.Context, args *execs.RunArgs, actionArgs []string) (*storageSmart, error) {
	r := args.Access.Run(ctx, args.ResourceName, readStorageInfoCMD)
	if r.ExitCode != 0 {
		return nil, errors.Reason("read storage smart: %d, %s", r.ExitCode, r.Stderr).Err()
	}
	storageType, storageState, err := getStorageSmartFieldValue(ctx, r.Stdout)
	return &storageSmart{
		StorageType:  storageType,
		StorageState: storageState,
	}, errors.Annotate(err, "read storage smart").Err()
}

// getStorageSmartFieldValue takes the raw output from the command line and return the field value of the storageSmart struct.
func getStorageSmartFieldValue(ctx context.Context, rawOutput string) (tlw.StorageType, StorageState, error) {
	rawOutput = strings.TrimSpace(rawOutput)
	if rawOutput == "" {
		return tlw.StorageTypeUnspecified, StorageStateUndefined, errors.Reason("get storageSmart field value: storage info is empty").Err()
	}
	storageInfoSlice := strings.Split(rawOutput, "\n")
	storageType, err := getStorageType(ctx, storageInfoSlice)
	if err != nil {
		return tlw.StorageTypeUnspecified, StorageStateUndefined, errors.Annotate(err, "get storageSmart field value").Err()
	}
	type getStorageStateFunc func(context.Context, []string) (StorageState, error)
	returnFunc := func(funcToCall getStorageStateFunc, storageType tlw.StorageType) (tlw.StorageType, StorageState, error) {
		storageState, err := funcToCall(ctx, storageInfoSlice)
		if err != nil {
			return storageType, StorageStateUndefined, errors.Annotate(err, "get storageSmart field value").Err()
		}
		return storageType, storageState, nil
	}
	if storageType == tlw.StorageTypeSSD {
		return returnFunc(getStorageStateForSSD, storageType)
	}
	if storageType == tlw.StorageTypeMMC {
		return returnFunc(getStorageStateForMMC, storageType)
	}
	if storageType == tlw.StorageTypeNVME {
		return returnFunc(getStorageStateForNVME, storageType)
	}
	return storageType, StorageStateUndefined, nil
}

const (
	// Example "SATA Version is: SATA 3.1, 6.0 Gb/s (current: 6.0 Gb/s)"
	ssdTypeStorageGlob = `SATA Version is:.*`
	// Example "   Extended CSD rev 1.7 (MMC 5.0)"
	mmcTypeStorageGlob = `\s*Extended CSD rev.*MMC (?P<version>\d+.\d+)`
	// Example "SMART/Health Information (NVMe Log 0x02, NSID 0xffffffff)"
	nvmeTypeStorageGlob = `.*NVMe Log .*`
)

// getStorageType extracts the storage type information from storageInfoSlice.
// return error if the regular expression cannot compile.
func getStorageType(ctx context.Context, storageInfoSlice []string) (tlw.StorageType, error) {
	log.Debug(ctx, "Extracting storage type")
	ssdTypeRegexp, err := regexp.Compile(ssdTypeStorageGlob)
	if err != nil {
		return tlw.StorageTypeUnspecified, errors.Annotate(err, "get storage type").Err()
	}
	mmcTypeRegexp, err := regexp.Compile(mmcTypeStorageGlob)
	if err != nil {
		return tlw.StorageTypeUnspecified, errors.Annotate(err, "get storage type").Err()
	}
	nvmeTypeRegexp, err := regexp.Compile(nvmeTypeStorageGlob)
	if err != nil {
		return tlw.StorageTypeUnspecified, errors.Annotate(err, "get storage type").Err()
	}
	for _, line := range storageInfoSlice {
		// check if storage type is SSD
		if ssdTypeRegexp.MatchString(line) {
			return tlw.StorageTypeSSD, nil
		}
		// check if storage type is MMC
		mMMC, err := getMapOfRegexpSubmatch(mmcTypeRegexp, line)
		if err == nil {
			log.Info(ctx, "Found line => "+line)
			if version, ok := mMMC["version"]; ok {
				log.Info(ctx, "Found eMMC device, version: %s", version)
			}
			return tlw.StorageTypeMMC, nil
		}
		// check if storage type is nvme
		if nvmeTypeRegexp.MatchString(line) {
			return tlw.StorageTypeNVME, nil
		}
	}
	return tlw.StorageTypeUnspecified, nil
}

const (
	// Field meaning and example line that have failing attribute
	// https://en.wikipedia.org/wiki/S.M.A.R.T.
	// ID# ATTRIBUTE_NAME     FLAGS    VALUE WORST THRESH FAIL RAW_VALUE
	// 184 End-to-End_Error   PO--CK   001   001   097    NOW  135
	ssdFailGlob            = `\s*(?P<param>\S+\s\S+)\s+[P-][O-][S-][R-][C-][K-](\s+\d{3}){3}\s+NOW`
	ssdRelocateSectorsGlob = `\s*\d\sReallocated_Sector_Ct\s*[P-][O-][S-][R-][C-][K-]\s*(?P<value>\d{3})\s*(?P<worst>\d{3})\s*(?P<thresh>\d{3})`
)

// getStorageStateForSSD read the info to detect state for SSD storage.
// return error if the regular expression cannot compile.
func getStorageStateForSSD(ctx context.Context, storageInfoSlice []string) (StorageState, error) {
	log.Info(ctx, "Extraction metrics for SSD storage")
	ssdFailRegexp, err := regexp.Compile(ssdFailGlob)
	if err != nil {
		return StorageStateUndefined, errors.Annotate(err, "get storage state for ssd").Err()
	}
	ssdRelocateSectorsRegexp, err := regexp.Compile(ssdRelocateSectorsGlob)
	if err != nil {
		return StorageStateUndefined, errors.Annotate(err, "get storage state for ssd").Err()
	}
	for _, line := range storageInfoSlice {
		_, err := getMapOfRegexpSubmatch(ssdFailRegexp, line)
		if err == nil {
			log.Debug(ctx, "Found fail line => %q", line)
			return StorageStateCritical, nil
		}
		mRelocate, err := getMapOfRegexpSubmatch(ssdRelocateSectorsRegexp, line)
		if err == nil {
			log.Debug(ctx, "Found critical line => %q", line)
			value, _ := strconv.ParseFloat(mRelocate["value"], 64)
			// manufacture set default value 100, if number started to grow then it is time to mark it.
			if value > 100 {
				return StorageStateWarning, nil
			}
		}
	}
	return StorageStateNormal, nil
}

const (
	// Ex:
	// Device life time type A [DEVICE_LIFE_TIME_EST_TYP_A: 0x01]
	// 0x00~9 means 0-90% band
	// 0x0a means 90-100% band
	// 0x0b means over 100% band
	mmcFailLevGlob = `.*(?P<param>DEVICE_LIFE_TIME_EST_TYP_.)]?: 0x0(?P<val>\S)` // life time persentage
	// Ex "Pre EOL information [PRE_EOL_INFO: 0x01]"
	// 0x00 - not defined
	// 0x01 - Normal
	// 0x02 - Warning, consumed 80% of the reserved blocks
	// 0x03 - Urgent, consumed 90% of the reserved blocks
	mmcFailEolGlob = `.*(?P<param>PRE_EOL_INFO)]?: 0x0(?P<val>\d)`
)

// getStorageStateForMMC read the info to detect state for MMC storage.
// return error if the regular expression cannot compile.
func getStorageStateForMMC(ctx context.Context, storageInfoSlice []string) (StorageState, error) {
	log.Info(ctx, "Extraction metrics for MMC storage")
	mmcFailLevRegexp, err := regexp.Compile(mmcFailLevGlob)
	if err != nil {
		return StorageStateUndefined, errors.Annotate(err, "get storage state for mmc").Err()
	}
	mmcFailEolRegexp, err := regexp.Compile(mmcFailEolGlob)
	if err != nil {
		return StorageStateUndefined, errors.Annotate(err, "get storage state for mmc").Err()
	}
	var eolValue int = 0
	var levValue int = -1
	for _, line := range storageInfoSlice {
		mLev, err := getMapOfRegexpSubmatch(mmcFailLevRegexp, line)
		if err == nil {
			param := mLev["val"]
			log.Debug(ctx, "Found line for lifetime estimate => %q", line)
			var val int
			if param == "a" {
				val = 100
			} else if param == "b" {
				val = 101
			} else {
				parsedVal, _ := strconv.ParseInt(param, 10, 64)
				val = int(parsedVal * 10)
			}
			if val > levValue {
				levValue = val
			}
			continue
		}
		mEol, err := getMapOfRegexpSubmatch(mmcFailEolRegexp, line)
		if err == nil {
			param := mEol["val"]
			log.Debug(ctx, "Found line for end-of-life => %q", line)
			parsedVal, _ := strconv.ParseInt(param, 10, 64)
			eolValue = int(parsedVal)
			break
		}
	}
	// set state based on end-of-life
	if eolValue == 3 {
		return StorageStateCritical, nil
	} else if eolValue == 2 {
		return StorageStateWarning, nil
	} else if eolValue == 1 {
		return StorageStateNormal, nil
		// set state based on life of estimates
	} else if levValue < 90 {
		return StorageStateNormal, nil
	} else if levValue < 100 {
		return StorageStateWarning, nil
	}
	return StorageStateCritical, nil
}

const (
	// Ex "Percentage Used:         100%"
	nvmeFailGlob = `Percentage Used:\s+(?P<param>(\d{1,3}))%`
)

// getStorageStateForNVME read the info to detect state for NVMe storage.
// return error if the regular expression cannot compile
func getStorageStateForNVME(ctx context.Context, storageInfoSlice []string) (StorageState, error) {
	log.Info(ctx, "Extraction metrics for NVMe storage")
	nvmeFailRegexp, err := regexp.Compile(nvmeFailGlob)
	if err != nil {
		return StorageStateUndefined, errors.Annotate(err, "get storage state for nvme").Err()
	}
	var usedValue int = -1
	for _, line := range storageInfoSlice {
		m, err := getMapOfRegexpSubmatch(nvmeFailRegexp, line)
		if err == nil {
			log.Debug(ctx, "Found line for usage => %q", line)
			val, convertErr := strconv.ParseInt(m["param"], 10, 64)
			if convertErr == nil {
				usedValue = int(val)
			} else {
				log.Debug(ctx, "Could not cast: %s to int", m["param"])
			}
			break
		}
	}
	if usedValue < 91 {
		return StorageStateNormal, nil
	}
	return StorageStateWarning, nil
}

// getMapOfRegexpSubmatch takes pattern of regex and the source string and returns
// the map containing the groups defined in the regex expression.
// Assumes the pattern can compile
// return error if it doesn't find any match
func getMapOfRegexpSubmatch(r *regexp.Regexp, source string) (map[string]string, error) {
	m := make(map[string]string)
	matches := r.FindStringSubmatch(source)
	if len(matches) < 1 {
		return m, errors.Reason("get map of regex submatch: no match found").Err()
	}
	// there is at least 1 match found
	names := r.SubexpNames()
	for i := range names {
		if i != 0 {
			m[names[i]] = matches[i]
		}
	}
	return m, nil
}
