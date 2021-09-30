// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// isTPMPresentExec confirms that the given DUT's TPM is present.
func isTPMPresentExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	_, err := ReadCryptoHomeStatusInfo(ctx, args)
	return errors.Annotate(err, "tpm present: cannot read crypto home status info").Err()
}

// isTPMInGoodStatusExec confirms that the given DUT's TPM is in good state.
func isTPMInGoodStatusExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	cryptoHS, err := ReadCryptoHomeStatusInfo(ctx, args)
	if err != nil {
		return errors.Annotate(err, "tpm in good status").Err()
	}
	enabled, enabledOk := cryptoHS.ReadBoolFromTPMField("enabled")
	canConnect, canConnectOk := cryptoHS.ReadBoolFromTPMField("can_connect")
	owned, ownedOk := cryptoHS.ReadBoolFromTPMField("owned")
	canLoadSrk, canLoadSrkOk := cryptoHS.ReadBoolFromTPMField("can_load_srk")
	canLoadSrkPk, canLoadSrkPkOk := cryptoHS.ReadBoolFromTPMField("can_load_srk_pubkey")
	lastErrorValue, lastErrorValueOk := cryptoHS.ReadFloat64FromTPMField("last_error")
	if !enabledOk || !canConnectOk || !ownedOk || !canLoadSrkOk || !canLoadSrkPkOk || !lastErrorValueOk {
		log.Error(ctx, `Cannot determine cryptohome valid status, skipping check`)
		return nil
	}
	if !enabled {
		log.Error(ctx, "TPM status: hardware is not working.")
		return errors.Reason("tpm in good status: tpm is not enabled").Err()
	}
	if !canConnect {
		return errors.Reason("tpm in good status: tpm connect failed -- last_error=%v", lastErrorValue).Err()
	}
	if owned && !canLoadSrk {
		return errors.Reason("tpm in good status: cannot load the tpm srk").Err()
	}
	if canLoadSrk && !canLoadSrkPk {
		return errors.Reason("tpm in good status: cannot load the tpm srk public key").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_is_tpm_present", isTPMPresentExec)
	execs.Register("cros_is_tpm_in_good_status", isTPMInGoodStatusExec)
}
