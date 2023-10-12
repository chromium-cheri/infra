// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// isOnDevTPMKernelVersionExec verifies dev's tpm kernel version is match to expected value.
//
// For dev-signed firmware, tpm_kernver reported from
// crossystem should always be 0x10001. Firmware update on DUTs with
// incorrect tpm_kernver may fail due to firmware rollback protection.
func matchDevTPMKernelVersionExec(ctx context.Context, info *execs.ExecInfo) error {
	err := cros.MatchCrossystemValueToExpectation(ctx, info.DefaultRunner(), "act_kernver", "0x00010001")
	if err != nil {
		err = cros.MatchCrossystemValueToExpectation(ctx, info.DefaultRunner(), "tpm_kernver", "0x00010001")
	}
	return errors.Annotate(err, "match dev tpm kernel version").Err()
}

// matchDevTPMFirmwareVersionExec verifies dev's tpm firmware version is match to expected value.
//
// For dev-signed firmware, tpm_fwver reported from
// crossystem should always be 0x10001. Firmware update on DUTs with
// incorrect tpm_fwver may fail due to firmware rollback protection.
func matchDevTPMFirmwareVersionExec(ctx context.Context, info *execs.ExecInfo) error {
	err := cros.MatchCrossystemValueToExpectation(ctx, info.DefaultRunner(), "act_fwver", "0x00010001")
	if err != nil {
		err = cros.MatchCrossystemValueToExpectation(ctx, info.DefaultRunner(), "tpm_fwver", "0x00010001")
	}
	return errors.Annotate(err, "match dev tpm firmware version").Err()
}

// isTPMPresentExec confirms that the given DUT's TPM is present.
func isTPMPresentExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	rawOutput, err := r(ctx, time.Minute, "tpm_manager_client status --nonsensitive")
	if err != nil {
		return errors.Annotate(err, "tpm present").Err()
	}
	if !strings.Contains(rawOutput, "status: STATUS_SUCCESS") {
		return errors.Reason("tpm present: tpm is not present").Err()
	}
	return nil
}

// isTPMInGoodStatusExec confirms that the given DUT's TPM is in good state.
func isTPMInGoodStatusExec(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	rawOutput, err := r(ctx, time.Minute, "tpm_manager_client status --nonsensitive")
	if err != nil {
		return errors.Annotate(err, "tpm in good status").Err()
	}
	enabled := strings.Contains(rawOutput, "is_enabled: true")
	if !enabled {
		log.Errorf(ctx, "TPM status: hardware is not working.")
		return errors.Reason("tpm in good status: tpm is not enabled").Err()
	}
	owned := strings.Contains(rawOutput, "is_owned: true")
	canLoadSrk := strings.Contains(rawOutput, "is_srk_default_auth: true")
	if owned && !canLoadSrk {
		return errors.Reason("tpm in good status: cannot load the tpm srk").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_match_dev_tpm_firmware_version", matchDevTPMFirmwareVersionExec)
	execs.Register("cros_match_dev_tpm_kernel_version", matchDevTPMKernelVersionExec)
	execs.Register("cros_is_tpm_present", isTPMPresentExec)
	execs.Register("cros_is_tpm_in_good_status", isTPMInGoodStatusExec)
}
