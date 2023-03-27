// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"os"
	"path/filepath"
	"time"

	log "github.com/golang/glog"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
)

func (b *Builder) setupRSP(ctx context.Context, step *Step) {
	ctx, span := trace.NewSpan(ctx, "setup-rsp")
	defer span.Close(nil)
	rsp := step.cmd.RSPFile
	if rsp == "" {
		return
	}
	content := step.cmd.RSPFileContent
	if log.V(1) {
		clog.Infof(ctx, "create rsp %q=%q", rsp, content)
	}
	err := b.hashFS.WriteFile(ctx, step.cmd.ExecRoot, rsp, content, false, time.Now(), nil)
	if err != nil {
		clog.Errorf(ctx, "Failed to create rsp %s: %v", rsp, err)
	}
}

func (b *Builder) teardownRSP(ctx context.Context, step *Step) {
	rsp := step.cmd.RSPFile
	if rsp == "" {
		return
	}
	if log.V(1) {
		clog.Infof(ctx, "remove rsp %q", rsp)
	}
	err := b.hashFS.Remove(ctx, step.cmd.ExecRoot, rsp)
	if err != nil {
		clog.Warningf(ctx, "failed to remove %s: %v", rsp, err)
	}
	// remove local file if it is used on local?
	err = os.Remove(filepath.Join(step.cmd.ExecRoot, rsp))
	if err != nil {
		clog.Warningf(ctx, "failed to remove %s: %v", rsp, err)
	}
}
