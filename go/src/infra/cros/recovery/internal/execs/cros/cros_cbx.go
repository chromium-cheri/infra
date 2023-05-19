// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Temporary check to see if device chromebook X state matches UFS. b/282236972
package cros

import (
	"context"
	"fmt"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/logger/metrics"
	"strconv"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

const (
	featureExplorerCbxCmd = "feature_explorer --help"
)

func verifyDeviceCbxMatchesUFS(ctx context.Context, info *execs.ExecInfo) error {
	ufsCbx := info.GetDut().GetChromeos().GetCbx()

	r := info.DefaultRunner()
	cbxFeatureOutput, err := r(ctx, time.Minute, featureExplorerCbxCmd)
	if err != nil {
		return errors.Annotate(err, "Error when reading cbx feature level").Err()
	}

	logging.Debugf(ctx, "echoyang-verify: %v %v\n", cbxFeatureOutput, err)
	if cbxFeatureOutput != strconv.FormatBool(ufsCbx) {
		info.AddObservation(metrics.NewStringObservation("cbx_validation", fmt.Sprintf("DUT: %v UFS: %v", cbxFeatureOutput, ufsCbx)))
		return errors.Reason("UFS and device CBX feature level are different").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_verify_cbx_matches_ufs", verifyDeviceCbxMatchesUFS)
}
