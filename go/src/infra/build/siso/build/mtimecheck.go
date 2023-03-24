// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"infra/build/siso/execute"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
	"time"

	log "github.com/golang/glog"
)

var errMissingInputs = errors.New("missing inputs")

func (b *Builder) mtimeCheck(ctx context.Context, step *Step) (bool, error) {
	ctx, span := trace.NewSpan(ctx, "mtime-check")
	defer span.Close(nil)

	out0, outmtime, cmdhash := outputMtime(ctx, b, step.cmd)
	lastIn, inmtime, err := inputMtime(ctx, b, step.cmd)
	if errors.Is(err, errMissingInputs) {
		// missing inputs in deps file? maybe need to rebuild.
		clog.Infof(ctx, "need: missing inputs")
		span.SetAttr("run-reason", "missing-inputs")
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if b.clobber {
		clog.Infof(ctx, "need: clobber")
		span.SetAttr("run-reason", "clobber")
		return false, nil
	} else if outmtime.IsZero() {
		clog.Infof(ctx, "need: output doesn't exist")
		span.SetAttr("run-reason", "no-output")
		return false, nil
	} else if inmtime.After(outmtime) {
		clog.Infof(ctx, "need: in:%s > out:%s %s: in:%s out:%s", lastIn, out0, inmtime.Sub(outmtime), inmtime, outmtime)
		span.SetAttr("run-reason", "dirty")
		return false, nil
	} else if !bytes.Equal(cmdhash, step.cmd.CmdHash) {
		clog.Infof(ctx, "need: cmdhash differ %q -> %q", hex.EncodeToString(cmdhash), hex.EncodeToString(step.cmd.CmdHash))
		span.SetAttr("run-reason", "cmdhash-update")
		return false, nil
	}
	clog.Infof(ctx, "skip: in:%s < out:%s %s", lastIn, out0, outmtime.Sub(inmtime))
	span.SetAttr("skip", true)
	if b.stats.skipped(ctx)%100 == 0 {
		b.skipped(ctx, step)
	}
	return true, nil
}

func outputMtime(ctx context.Context, b *Builder, cmd *execute.Cmd) (string, time.Time, []byte) {
	var oerr error
	var outmtime time.Time
	var outcmdhash []byte
	out0 := ""
	for i, out := range cmd.Outputs {
		fi, err := b.hashFS.Stat(ctx, b.path.ExecRoot, out)
		if err != nil {
			if oerr == nil {
				out0 = out
				oerr = err
			}
			continue
		}
		if log.V(1) {
			clog.Infof(ctx, "out-cmdhash %d:%s %s", i, out, hex.EncodeToString(fi.CmdHash()))
		}
		if i == 0 {
			outcmdhash = fi.CmdHash()
		}
		if !bytes.Equal(outcmdhash, fi.CmdHash()) {
			if log.V(1) {
				clog.Infof(ctx, "out-cmdhash differ %s %s->%s", out, hex.EncodeToString(outcmdhash), hex.EncodeToString(fi.CmdHash()))
			}
			outcmdhash = nil
		}
		if outmtime.IsZero() {
			outmtime = fi.ModTime()
			out0 = out
			continue
		}
		if outmtime.After(fi.ModTime()) {
			outmtime = fi.ModTime()
			out0 = out
		}
	}
	if oerr != nil {
		outmtime = time.Time{}
	}
	return out0, outmtime, outcmdhash
}

func inputMtime(ctx context.Context, b *Builder, cmd *execute.Cmd) (string, time.Time, error) {
	var inmtime time.Time
	lastIn := ""
	for _, in := range cmd.Inputs {
		fi, err := b.hashFS.Stat(ctx, b.path.ExecRoot, in)
		if err != nil {
			clog.Warningf(ctx, "missing input %s: %v", in, err)
			return "", inmtime, fmt.Errorf("%w %s for %s: %v", errMissingInputs, cmd, in, err)
		}
		if inmtime.Before(fi.ModTime()) {
			inmtime = fi.ModTime()
			lastIn = in
		}
	}
	return lastIn, inmtime, nil
}
