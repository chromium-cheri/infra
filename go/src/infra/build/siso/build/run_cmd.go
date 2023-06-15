// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	log "github.com/golang/glog"
	"golang.org/x/exp/slices"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi"
)

// runCmdWithCache checks and returns the ActionResult cache,
// or runs the command if the cache doesn't exist.
func (b *Builder) runCmdWithCache(ctx context.Context, step *Step, allowLocalFallback bool) error {
	dedupInputs(ctx, step.cmd)
	if b.cache != nil && step.cmd.Pure && b.reCacheEnableRead && !step.useReclient() {
		err := b.cacheSema.Do(ctx, func(ctx context.Context) error {
			start := time.Now()
			err := b.cache.GetActionResult(ctx, step.cmd)
			if err != nil {
				return err
			}
			err = b.outputs(ctx, step)
			if err != nil {
				return err
			}
			b.stats.cacheHit(ctx)
			b.progressStepCacheHit(ctx, step)
			step.metrics.Cached = true
			step.metrics.RunTime = IntervalMetric(time.Since(start))
			step.metrics.done(ctx, step)
			// need to update deps for cache hit for deps=gcc, msvc.
			// even if cache hit, deps should be updated with gcc depsfile,
			// or with msvc showIncludes outputs.
			err = b.updateDeps(ctx, step)
			if err != nil {
				clog.Warningf(ctx, "failed to update deps %s: %v", step, err)
			}
			return nil
		})
		if err == nil {
			return nil
		}
		clog.Infof(ctx, "cmd cache miss: %v", err)
	}
	for _, cmd := range step.cmd.Args {
		if strings.Contains(cmd, "python3") {
			clog.Infof(ctx, "python3 command run: %v", step.cmd.Args)
		}
	}
	if step.cmd.Desc == "ACTION //services/network/public/mojom:mojom__parser(//build/toolchain/linux:clang_x64)" {
		fmt.Println(strings.Join(step.cmd.Inputs, ","))
		clog.Infof(ctx, "mojo taim!")
	}
	err := b.runCmd(ctx, step, allowLocalFallback)
	if err != nil {
		if !allowLocalFallback {
			clog.Warningf(ctx, "step fail->!localFallback")
			return fmt.Errorf("run for %s [no allowLocalFallback]: %w", step, err)
		}
		return fmt.Errorf("run for %s: %w", step, err)
	}
	if step.cmd.Desc == "ACTION //services/network/public/mojom:mojom__parser(//build/toolchain/linux:clang_x64)" {
		clog.Errorf(ctx, "mojo worekd!")
	}
	// TODO(b/266518906): enable reCacheEnableWrite option for read-only client.
	return b.outputs(ctx, step)
}

// runCmd runs the command remotely if step is remote executable and remoteexec is configured,
// or locally if step is not remote executable, remoteexec is not configured or failed and allowLocalFallback is true.
func (b *Builder) runCmd(ctx context.Context, step *Step, allowLocalFallback bool) error {
	ctx, span := trace.NewSpan(ctx, "run")
	defer span.Close(nil)
	if log.V(1) {
		clog.Infof(ctx, "run %s [allow-localfallback=%t]", step.cmd.Desc, allowLocalFallback)
	}
	// Criteria for remote executable:
	// - Allow remote if available and command has platform container-image property.
	// - Allow reproxy if available and command has labels set and experiment enabled.
	// If the command doesn't meet either criteria, fallback to local.
	// Any further validation should be done in the exec handler, not here.
	allowRemote := b.remoteExec != nil && len(step.cmd.Platform) > 0 && step.cmd.Platform["container-image"] != ""
	allowREProxy := b.reproxyExec != nil && len(step.cmd.REProxyConfig.Labels) > 0 && experiments.Enabled("use-reproxy", "enable use-reproxy")
	if step.cmd.Pure && (allowRemote || allowREProxy) {
		var err error
		if experiments.Enabled("use-reproxy", "enable use-reproxy") {
			err = b.runReproxy(ctx, step)
		} else {
			err = b.runRemote(ctx, step)
		}
		if err == nil {
			// need to check remote outptus matches cmd.Outputs?
			return nil
		}
		if errors.Is(err, context.Canceled) {
			return err
		}
		if errors.Is(err, reapi.ErrBadPlatformContainerImage) {
			return err
		}
		if !allowLocalFallback {
			return fmt.Errorf("no allow-localfallback: %w", err)
		}
		if errors.Is(err, errNotRelocatable) {
			clog.Errorf(ctx, "not relocatable: %v", err)
			return err
		}
		b.stats.localFallback(ctx)
		if step.cmd.Desc == "CXX obj/ui/qt/qt_interface/qt_interface.o" || step.cmd.Desc == "CXX obj/ui/qt/qt6_shim/qt6_shim_moc.o" ||
			step.cmd.Desc == "CXX obj/ui/qt/qt5_shim/qt5_shim_moc.o" || step.cmd.Desc == "CXX obj/ui/qt/qt5_shim/qt_shim.o" ||
			step.cmd.Desc == "CXX obj/ui/qt/qt6_shim/qt_shim.o" ||
			step.cmd.Desc == "CXX obj/third_party/blink/renderer/modules/device_posture/device_posture/device_posture.o" || step.cmd.Desc == "CXX obj/third_party/blink/renderer/modules/clipboard/clipboard/clipboard_writer.o" ||
			step.cmd.Desc == "CXX obj/third_party/blink/renderer/modules/remoteplayback/remoteplayback/remote_playback_metrics.o" || step.cmd.Desc == "CXX obj/components/cdm/common/common/cdm_message_generator.o" {
			clog.Errorf(ctx, "manual local fallback for %s", step.cmd.Desc)
			return b.runLocal(ctx, step)
		}
		if slices.Contains(step.cmd.Args, "../../mojo/public/tools/mojom/mojom_parser.py") {
			clog.Errorf(ctx, "mojo local fallback for %s, step.Cmd=%v", step.cmd.Desc, step.cmd)
		}
		if experiments.Enabled("no-fallback", "remote-exec %s failed. no-fallback", step) {
			return fmt.Errorf("remote-exec %s failed no-fallback: %w", step.cmd.ActionDigest(), err)
		}
		step.metrics.Fallback = true
	}
	if !allowLocalFallback {
		return errors.New("no allow-localfallback")
	}
	return b.runLocal(ctx, step)
}
