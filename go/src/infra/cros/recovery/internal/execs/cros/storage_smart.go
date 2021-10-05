// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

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

type storageState string

const (
	storageStateNomral    storageState = "NORMAL"
	storageStateWarning   storageState = "WARNING"
	storageStateCritical  storageState = "CRITICAL"
	storageStateUndefined storageState = "UNDEFINED"
)

type storageSmart struct {
	storageType  tlw.StorageType
	storageState storageState
}

// ParseStorageInfo reads the storage info from SMART.
// The info will be located as collection of lines
func ParseStorageInfo(ctx context.Context, args *execs.RunArgs, actionArgs []string) (*storageSmart, error) {
	storageInfoCommand := ". /usr/share/misc/storage-info-common.sh; get_storage_info"
	r := args.Access.Run(ctx, args.ResourceName, storageInfoCommand)
	if r.ExitCode != 0 {
		return nil, errors.Reason("parse storage info: failed, code: %d, %s", r.ExitCode, r.Stderr).Err()
	}
	rawOutput := strings.TrimSpace(r.Stdout)
	if rawOutput == "" {
		return nil, errors.Reason("parse stroage info: storage info is empty").Err()
	}
	storageInfoSlice := strings.Split(rawOutput, "\n")
	storageType, err := getStorageType(ctx, storageInfoSlice)
	if err != nil {
		return nil, errors.Reason("parse storage info: cannot get storage type info").Err()
	}
	if storageType == tlw.StorageTypeSSD {
		state, err := getStorageStateForSSD(ctx, storageInfoSlice)
		return &storageSmart{
			storageType:  tlw.StorageTypeSSD,
			storageState: state,
		}, errors.Annotate(err, "parse storage info").Err()
	} else if storageType == tlw.StorageTypeMMC {
		state, err := getStorageStateForMMC(ctx, storageInfoSlice)
		return &storageSmart{
			storageType:  tlw.StorageTypeMMC,
			storageState: state,
		}, errors.Annotate(err, "parse storage info").Err()
	} else if storageType == tlw.StorageTypeNVME {
		state, err := getStorageStateForNVME(ctx, storageInfoSlice)
		return &storageSmart{
			storageType:  tlw.StorageTypeNVME,
			storageState: state,
		}, errors.Annotate(err, "parse storage info").Err()
	} else {
		return &storageSmart{
			storageType:  tlw.StorageTypeUnspecified,
			storageState: storageStateUndefined,
		}, errors.Reason("parse storage info: both storage type and storage state cannot be determined").Err()
	}
}

const (
	// Example "SATA Version is: SATA 3.1, 6.0 Gb/s (current: 6.0 Gb/s)"
	sataPattern = `SATA Version is:.*`
	// Example "   Extended CSD rev 1.7 (MMC 5.0)"
	mmcPattern = `\s*Extended CSD rev.*MMC (\d+.\d+)`
	// Example "SMART/Health Information (NVMe Log 0x02, NSID 0xffffffff)"
	nvmePattern = `.*NVMe Log .*`
)

func getStorageType(ctx context.Context, storageInfoSlice []string) (tlw.StorageType, error) {
	log.Debug(ctx, "Extracting storage type")
	for _, line := range storageInfoSlice {
		// check if storage type is SSD
		isSSD, err := regexp.MatchString(sataPattern, line)
		if err != nil {
			return tlw.StorageTypeUnspecified, errors.Annotate(err, "match storage type pattern to line").Err()
		}
		if isSSD {
			return tlw.StorageTypeSSD, nil
		}
		// check if storage type is MMC
		p, err := regexp.Compile(mmcPattern)
		if err != nil {
			return tlw.StorageTypeUnspecified, errors.Annotate(err, "match storage type pattern to line").Err()
		}
		parts := p.FindStringSubmatch(line)
		if len(parts) == 2 {
			log.Info(ctx, "Found eMMC device, version: %s", parts[1])
			log.Info(ctx, "Found line => "+line)
			return tlw.StorageTypeMMC, nil
		}
		// check if storage type is nvme
		isNVME, err := regexp.MatchString(nvmePattern, line)
		if err != nil {
			return tlw.StorageTypeUnspecified, errors.Annotate(err, "match storage type pattern to line").Err()
		}
		if isNVME {
			return tlw.StorageTypeNVME, nil
		}
	}
	return tlw.StorageTypeUnspecified, errors.Reason("match storage type pattern to line: storage type cannot be determined").Err()
}

const (
	// Field meaning and example line that have failing attribute
	// https://en.wikipedia.org/wiki/S.M.A.R.T.
	// ID# ATTRIBUTE_NAME     FLAGS    VALUE WORST THRESH FAIL RAW_VALUE
	// 184 End-to-End_Error   PO--CK   001   001   097    NOW  135
	ssdFailPattern = `
		\s*(?P<param>\S+\s\S+)
		\s+[P-][O-][S-][R-][C-][K-]
		(\s+\d{3}){3}
		\s+NOW
	`
	ssdRelocateSectorsPattern = `
		\s*\d\sReallocated_Sector_Ct
		\s*[P-][O-][S-][R-][C-][K-] 
		\s*(?P<value>\d{3}) 
		\s*(?P<worst>\d{3}) 
		\s*(?P<thresh>\d{3})
	`
)

// getStorageStateForSSD read the info to detect state for SSD storage.
func getStorageStateForSSD(ctx context.Context, storageInfoSlice []string) (storageState, error) {
	log.Info(ctx, "Extraction metrics for SSD storage")
	ssdFailR, err := regexp.Compile(ssdFailPattern)
	if err != nil {
		return storageStateUndefined, errors.Annotate(err, "get storage state for ssd").Err()
	}
	for _, line := range storageInfoSlice {
		if ssdFailR.MatchString(line) {
			log.Debug(ctx, "Found fail line => %q", line)
			return storageStateCritical, nil
		}
		m, err := getMapOfRegexpSubmatch(ssdRelocateSectorsPattern, line)
		if err == nil {
			log.Debug(ctx, "Found critical line => %q", line)
			value, err := strconv.ParseFloat(m["value"], 64)
			if err != nil {
				return storageStateUndefined, errors.Annotate(err, "get storage state for ssd").Err()
			}
			// manufacture set default value 100, if number started to grow then it is time to mark it.
			if value > 100 {
				return storageStateWarning, nil
			}
		}
	}
	return storageStateNomral, nil
}

const (
	// Ex:
	// Device life time type A [DEVICE_LIFE_TIME_EST_TYP_A: 0x01]
	// 0x00~9 means 0-90% band
	// 0x0a means 90-100% band
	// 0x0b means over 100% band
	mmcFailLevPattern = `.*(?P<param>DEVICE_LIFE_TIME_EST_TYP_.)]?: 0x0(?P<val>\S)` // life time persentage
	// Ex "Pre EOL information [PRE_EOL_INFO: 0x01]"
	// 0x00 - not defined
	// 0x01 - Normal
	// 0x02 - Warning, consumed 80% of the reserved blocks
	// 0x03 - Urgent, consumed 90% of the reserved blocks
	mmcFailEolPattern = `.*(?P<param>PRE_EOL_INFO.)]?: 0x0(?P<val>\d)`
)

// getStorageStateForMMC read the info to detect state for MMC storage.
func getStorageStateForMMC(ctx context.Context, storageInfoSlice []string) (storageState, error) {
	log.Info(ctx, "Extraction metrics for MMC storage")
	var eolValue int = 0
	var levValue int = -1
	for _, line := range storageInfoSlice {
		mLev, err := getMapOfRegexpSubmatch(mmcFailLevPattern, line)
		if err == nil {
			param := mLev["val"]
			log.Debug(ctx, "Found line for lifetime estimate => %q", line)
			var val int
			if "a" == param {
				val = 100
			} else if "b" == param {
				val = 101
			} else {
				parsedVal, err := strconv.ParseInt(param, 10, 64)
				if err != nil {
					return storageStateUndefined, errors.Annotate(err, "get storage state for mmc").Err()
				}
				val = int(parsedVal * 10)
			}
			if val > levValue {
				levValue = val
			}
			continue
		}
		mEol, err := getMapOfRegexpSubmatch(mmcFailEolPattern, line)
		if err == nil {
			param := mEol["val"]
			log.Debug(ctx, "Found line for end-of-life => %q", line)
			parsedVal, err := strconv.ParseInt(param, 10, 64)
			if err != nil {
				return storageStateUndefined, errors.Annotate(err, "get storage state for mmc").Err()
			}
			eolValue = int(parsedVal)
			break
		}
	}
	// set state based on end-of-life
	if eolValue == 3 {
		return storageStateCritical, nil
	} else if eolValue == 2 {
		return storageStateWarning, nil
	} else if eolValue == 1 {
		return storageStateNomral, nil
		// set state based on life of estimates
	} else if levValue < 90 {
		return storageStateNomral, nil
	} else if levValue < 100 {
		return storageStateCritical, nil
	}
	return storageStateCritical, nil
}

const (
	// Ex "Percentage Used:         100%"
	nvmeFailPattern = `Percentage Used:\s+(?P<param>(\d{1,3}))%`
)

// getStorageStateForNVME read the info to detect state for NVMe storage.
func getStorageStateForNVME(ctx context.Context, storageInfoSlice []string) (storageState, error) {
	log.Info(ctx, "Extraction metrics for NVMe storage")
	var usedValue int = -1
	for _, line := range storageInfoSlice {
		m, err := getMapOfRegexpSubmatch(nvmeFailPattern, line)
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
		return storageStateNomral, nil
	}
	return storageStateWarning, nil
}

// getMapOfRegexpSubmatch takes pattern of regex and the source string and returns
// the map containing the groups defined in the regex expression.
func getMapOfRegexpSubmatch(pattern string, source string) (map[string]string, error) {
	r, err := regexp.Compile(pattern)
	if err != nil {
		return nil, errors.Annotate(err, "get map of regex submatch").Err()
	}
	matches := r.FindStringSubmatch(source)
	if len(matches) < 1 {
		return nil, errors.Reason("get map of regex submatch: no match found").Err()
	}
	m := make(map[string]string)
	names := r.SubexpNames()
	for i := range names {
		if i != 0 {
			m[names[i]] = matches[i]
		}
	}
	return m, nil
}
