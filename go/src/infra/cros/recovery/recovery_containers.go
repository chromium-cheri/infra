// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recovery

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/recovery/ctr"
	"infra/cros/recovery/internal/log"
)

func prepareCTR(ctx context.Context, args *RunArgs) (_ ctr.Info, rErr error) {
	log.Infof(ctx, "Pull CTR CIPD")
	if args.ShowSteps {
		var step *build.Step
		step, ctx = build.StartStep(ctx, "Start CTR CIPD")
		defer func() { step.End(rErr) }()
		stepLogCloser := log.AddStepLog(ctx, args.Logger, step, "execution details")
		defer func() { stepLogCloser() }()
	}
	if args != nil && args.metricSaver != nil {
		taskMetric := args.newMetric(args.UnitName, "Start CTR server")
		defer (func() {
			taskMetric.UpdateStatus(rErr)
			if mErr := args.metricSaver(taskMetric); mErr != nil {
				args.Logger.Errorf("Fail to save task metric: %s", mErr)
			}
		})()
	}
	ctrInfo, err := ctr.New(ctx, args.LogRoot)
	if err != nil {
		return nil, errors.Annotate(err, "prepare CTR").Err()
	}
	if err := ctrInfo.Start(ctx); err != nil {
		return nil, errors.Annotate(err, "prepare CTR").Err()
	}
	return ctrInfo, nil
}
