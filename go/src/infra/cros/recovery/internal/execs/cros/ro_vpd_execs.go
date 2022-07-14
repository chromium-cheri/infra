// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	// readCrosConfigHasSkuNumberCommand reads from cros_config with path=/cros-healthd/cached-vpd and prop=has-sku-number.
	readCrosConfigHasSkuNumberCommand = "cros_config /cros-healthd/cached-vpd has-sku-number"
	// readRoVPDSkuNumberCommand reads the value of sku_number from RO_VPD.
	readRoVPDSkuNumberCommand = "vpd -i RO_VPD -g sku_number"
	// setRoVPDFakeSkuNumberCommand sets a fake sku_number in RO_VPD.
	setRoVPDFakeSkuNumberCommand = "vpd -s sku_number=EXAMPLE-SKU"
)

// checkSkuNumber confirms that sku_number is present in RO_VPD if it is required on the device.
func checkSkuNumber(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()

	// Read has-sku-number from cros_config.
	// If has-sku-number is not true (e.g. unspecified or false), sku_number is not required.
	hasSkuNumber, err := r(ctx, time.Minute, readCrosConfigHasSkuNumberCommand)
	if err != nil {
		return errors.Annotate(err, "get has-sku-number").Err()
	}
	if hasSkuNumber != "true" {
		// sku_number is not required.
		return nil
	}

	if _, err := r(ctx, time.Minute, readRoVPDSkuNumberCommand); err != nil {
		return errors.Annotate(err, "sku_number missing in RO_VPD").Err()
	}
	log.Infof(ctx, "sku_number is present in RO_VPD")
	return nil
}

// setSkuNumber sets a fake sku_number in RO_VPD.
func setFakeSkuNumber(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	if _, err := r(ctx, time.Minute, setRoVPDFakeSkuNumberCommand); err != nil {
		return errors.Annotate(err, "cannot set fake sku_number").Err()
	}
	log.Infof(ctx, "set fake sku_number successfully")
	return nil
}

func init() {
	execs.Register("cros_check_ro_vpd_sku_number", checkSkuNumber)
	execs.Register("cros_set_fake_ro_vpd_sku_number", setFakeSkuNumber)
}
