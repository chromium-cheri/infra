// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package base

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"infra/libs/cipkg_new/base/actions"
	"infra/libs/cipkg_new/core"

	"go.chromium.org/luci/common/logging"
)

type ExecutionContext struct {
	OutputDir  string
	WorkingDir string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer

	context.Context
}

func Execute(ctx *ExecutionContext, drv *core.Derivation) error {
	cmd := exec.CommandContext(ctx, drv.Args[0], drv.Args[1:]...)
	cmd.Path = drv.Args[0]
	cmd.Dir = ctx.WorkingDir
	cmd.Stdin = ctx.Stdin
	cmd.Stdout = ctx.Stdout
	cmd.Stderr = ctx.Stderr
	cmd.Env = append([]string{
		"out=" + ctx.OutputDir,
	}, drv.Env...)
	return cmd.Run()
}

type Executor func(ctx *ExecutionContext, drv *core.Derivation) error

type BuildPlan struct {
	pkgs    []actions.Package
	added   map[string]struct{}
	tempDir string
}

func NewBuildPlan(tempDir string) *BuildPlan {
	return &BuildPlan{
		added:   make(map[string]struct{}),
		tempDir: tempDir,
	}
}

func (b *BuildPlan) Add(pkg actions.Package) {
	if _, ok := b.added[pkg.PackageID]; ok {
		return
	}

	available := pkg.Handler.Status().Available
	for _, d := range pkg.Dependencies {
		if available && !d.Runtime {
			continue
		}
		b.Add(d.Package)
	}

	b.pkgs = append(b.pkgs, pkg)
	b.added[pkg.PackageID] = struct{}{}
	return
}

// BuildAll builds packages added to the plan and all their dependencies.
// All packages will be dereferenced after the build. Leave it to the user
// to decide those of which packages will be used at the runtime. There may
// be a chance that a package is removed during the short amount of time.
// But since IncRef will update the last accessed timestam, this is highly
// unlikely. And even if it's happened, we can retry the process.
func (b *BuildPlan) BuildAll(ctx context.Context, fn Executor) (err error) {
	var cleanupFuncs []func() error
	defer func() {
		for _, f := range cleanupFuncs {
			err = errors.Join(err, f())
		}
	}()

	for _, pkg := range b.pkgs {
		// if package has been built, we don't need to build it again - but we still
		// need to refer the package since its content may be used by others.
		if st := pkg.Handler.Status(); st.Available {
			if err := pkg.Handler.IncRef(); err != nil {
				return fmt.Errorf("failed to reference the package: %s: %w", pkg.PackageID, err)
			}
			cleanupFuncs = append(cleanupFuncs, pkg.Handler.DecRef)
			continue
		}

		if err := pkg.Handler.Build(func() error {
			logging.Infof(ctx, "build package %s", pkg.PackageID)
			d, err := os.MkdirTemp(b.tempDir, fmt.Sprintf("%s-", pkg.PackageID))
			if err != nil {
				return err
			}

			var out strings.Builder
			ectx := &ExecutionContext{
				OutputDir:  pkg.Handler.OutputDirectory(),
				WorkingDir: d,
				Stdout:     &out,
				Stderr:     &out,
				Context:    ctx,
			}
			if err := Execute(ectx, pkg.Derivation); err != nil {
				logging.Errorf(ctx, "%s", out.String())
				return err
			}
			logging.Debugf(ctx, "%s", out.String())
			return nil
		}); err != nil {
			return fmt.Errorf("failed to build package : %s: %w", pkg.Derivation, err)
		}
		if err := pkg.Handler.IncRef(); err != nil {
			return fmt.Errorf("failed to reference the package: %s: %w", pkg.PackageID, err)
		}
		cleanupFuncs = append(cleanupFuncs, pkg.Handler.DecRef)
	}

	return nil
}
