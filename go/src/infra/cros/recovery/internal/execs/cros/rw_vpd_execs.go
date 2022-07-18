// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// RwVPDMap are the default requared values for RW_VPD
var RwVPDMap = map[string]string{
	"should_send_rlz_ping": "0",
	"gbind_attribute":      "=CikKIKxeOtv7AqiCHCDBHkyLN-HF0S7JRcZgsoIRvkPlfMqaEAAaA2V2ZRCX0O3NBg==",
	"ubind_attribute":      "=CikKILiLqJanLAzsXFuVPmfc_aOZxnyNirT9iesdM6kt59x6EAEaA2V2ZRCIkb3GCQ==",
}

const (
	// readRwVPDValuesCmdGlob reads the value of VPD key from RW_VPD partition by name.
	readRwVPDValuesCmdGlob = "vpd -i RW_VPD -g %s"
	//listRwVPDValuesCmd lists RW_VPD values
	listRwVPDValuesCmd = "vpd -i RW_VPD -l"
	// setRwVpdValueCmd sets a RW_VPD values
	setRwVpdValueCmd = "vpd -i RW_VPD -s %s=%s"
)

// areRequiredRWVPDKeysPresentExec confirms that there is no required RW_VPD keys missing on the device.
func areRequiredRWVPDKeysPresentExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	for k := range RwVPDMap {
		cmd := fmt.Sprintf(readRwVPDValuesCmdGlob, k)
		if _, err := r(ctx, time.Minute, cmd); err != nil {
			return errors.Annotate(err, "any rw vpd keys missing").Err()
		}
	}
	log.Infof(ctx, "no rw_vpd values missing")
	return nil
}

// canListRWVPDKeysExec checks whether any special errors are
// encountered during listing the RW VPD values.
func canListRWVPDKeysExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	_, err := r(ctx, time.Minute, listRwVPDValuesCmd)
	// We only care about error codes 11 (VPDErrInvalid) and 12
	// (VPDErrDecode) following the logic in legacy repair.
	if execs.VPDErrInvalid.In(err) {
		// Error in VPD.
		log.Debugf(ctx, "Can List RW VPD Keys: Invalid VPD.")
		return errors.Annotate(err, "can list rw vpd keys").Err()
	} else if execs.VPDErrDecode.In(err) {
		// Error when decoding VPD blob.
		log.Debugf(ctx, "Can List RW VPD Keys: Error when decoding VPD blob.")
		return errors.Annotate(err, "can list rw vpd keys").Err()
	} else if err != nil {
		log.Debugf(ctx, "Not Critical: %s", err)
	}
	return nil
}

// CrosImageStableVersion returns the stable image expected to be
// present on the device.
//
// This ChromeOS image name as part of stable version.  Example:
// board-release/R90-13816.47.0.
func CrosImageStableVersion(ctx context.Context, info *execs.ExecInfo) (string, error) {
	if info.RunArgs.DUT != nil {
		sv, err := info.Versioner().Cros(ctx, info.RunArgs.DUT.Name)
		if err != nil {
			return "", errors.Annotate(err, "cros image stable version").Err()
		}
		log.Debugf(ctx, "Cros Image Stable Version :%q", sv.OSImage)
		if sv.OSImage != "" && strings.Contains(sv.OSImage, "/") {
			return sv.OSImage, nil
		}
	}
	return "", errors.Reason("cros image stable version: not found").Err()
}

// expectedCrosImageFoundExec determines whether the expected Cros
// Image exists on the device.
func expectedCrosImageFoundExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	actualImage, err := releaseBuildPath(ctx, r)
	if err != nil {
		return errors.Annotate(err, "restoreRWPVDKeys").Err()
	}
	expectedStableImage, err := CrosImageStableVersion(ctx, info)
	if err != nil {
		return errors.Annotate(err, "restoreRWPVDKeys").Err()
	}
	if actualImage != expectedStableImage {
		if _, err := r(ctx, time.Minute, fmt.Sprintf("touch %s", provisionFailed)); err != nil {
			return errors.Annotate(err, "restoreRWPVDKeys").Err()
		}
		if _, err := r(ctx, time.Minute, fmt.Sprintf("touch %s", provisionFailedMarker)); err != nil {
			return errors.Annotate(err, "restoreRWPVDKeys").Err()
		}
		log.Debugf(ctx, "Restore RW VPD Keys: Placed request to re-image the host")
	} else {
		log.Debugf(ctx, "Restore RW VPD Keys: host is on stable version %s", actualImage)
	}
	return nil
}

// requestHostReimageExec places a re-image request on the device.
func requestHostReimageExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	if _, err := r(ctx, time.Minute, fmt.Sprintf("touch %s", provisionFailed)); err != nil {
		return errors.Annotate(err, "request host reimage").Err()
	}
	if _, err := r(ctx, time.Minute, fmt.Sprintf("touch %s", provisionFailedMarker)); err != nil {
		return errors.Annotate(err, "request host reimage").Err()
	}
	log.Debugf(ctx, "Request Host Reimage: Placed request to re-image the host")
	return nil
}

// eraseRWVPDExec erases any existing RW-VPD by resetting the flash
// memory of RW_VPD on the device.
func eraseRWVPDExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	if _, err := r(ctx, time.Minute, "flashrom", "-p", "host", "-i", "RW_VPD", "-E"); err != nil {
		return errors.Annotate(err, "erase rw vpd").Err()
	}
	return nil
}

// restoreRWVPDKeys will restore the values of RW VPD keys from the
// set of known values.
func restoreRWVPDKeysExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	for k, v := range RwVPDMap {
		if out, err := r(ctx, time.Minute, fmt.Sprintf(readRwVPDValuesCmdGlob, k)); err != nil {
			log.Debugf(ctx, "Restore RW VPD Keys: setting value  %s:%s", k, v)
			if _, err := r(ctx, time.Minute, fmt.Sprintf(setRwVpdValueCmd, k, v)); err != nil {
				log.Debugf(ctx, "Restore RW VPD Keys: failed to set value for %s", k)
				return errors.Reason("Restore RW VPD Keys: could not restore the value for key %s", k).Err()
			}
		} else {
			log.Debugf(ctx, "Restore RW VPD Keys: skipping fix for %s:%s", k, out)
		}
	}
	return nil
}

func init() {
	execs.Register("cros_are_required_rw_vpd_keys_present", areRequiredRWVPDKeysPresentExec)
	execs.Register("cros_can_list_rw_vpd_keys", canListRWVPDKeysExec)
	execs.Register("cros_expected_image_found", expectedCrosImageFoundExec)
	execs.Register("cros_request_host_reimage", requestHostReimageExec)
	execs.Register("cros_erase_rw_vpd", eraseRWVPDExec)
	execs.Register("cros_restore_rw_vpd_keys", restoreRWVPDKeysExec)
}
