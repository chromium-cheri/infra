// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"time"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
)

func (b *Builder) runReproxy(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "run-remote")
	defer span.Close(nil)
	clog.Infof(ctx, "run remote %s", step.cmd.Desc)
	// log.Errorf("about to call b.reproxySema.Do")
	err := b.reproxySema.Do(ctx, func(ctx context.Context) error {
		started := time.Now()
		clog.Infof(ctx, "step state: remote exec")
		step.setPhase(stepRemoteRun)
		// log.Errorf("about to call reproxyExec.run")
		err := b.reproxyExec.Run(ctx, step.cmd)
		// log.Errorf("just finished reproxyExec.run with err=%v", err)
		step.setPhase(stepOutput)
		b.stats.remoteDone(ctx, err)
		if err == nil {
			step.metrics.IsRemote = true
		}
		step.metrics.RunTime = IntervalMetric(time.Since(started))
		step.metrics.done(ctx, step)
		return err
	})
	if err != nil {
		return err
	}
	// need to update deps for remote exec for deps=gcc with depsfile,
	// or deps=msvc with showIncludes
	if err = b.updateDeps(ctx, step); err != nil {
		clog.Warningf(ctx, "failed to update deps: %v", err)
	}
	return err
}
