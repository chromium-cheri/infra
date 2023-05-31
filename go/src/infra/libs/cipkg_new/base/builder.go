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
	"path/filepath"
	"strings"

	"infra/libs/cipkg_new/base/actions"
	"infra/libs/cipkg_new/base/generators"
	"infra/libs/cipkg_new/core"

	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type PreExecuteHook func(ctx context.Context, pkg actions.Package) error

type ExecutionContext struct {
	OutputDir  string
	WorkingDir string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer

	context.Context
}

type Executor func(ctx *ExecutionContext, drv *core.Derivation) error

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

type ExecutionPlan struct {
	pkgs  []actions.Package
	added map[string]struct{}
}

func NewExecutionPlan(pkgs []actions.Package) *ExecutionPlan {
	p := &ExecutionPlan{
		added: make(map[string]struct{}),
	}
	for _, pkg := range pkgs {
		p.add(pkg)
	}
	return p
}

func (b *ExecutionPlan) add(pkg actions.Package) {
	if _, ok := b.added[pkg.PackageID]; ok {
		return
	}

	b.added[pkg.PackageID] = struct{}{}
	for _, d := range pkg.Dependencies {
		if pkg.Handler.Status().Available && !d.Runtime {
			continue
		}
		b.add(d.Package)
	}
	b.pkgs = append(b.pkgs, pkg)
}

func (b *ExecutionPlan) PreExecute(ctx context.Context, preExecFn PreExecuteHook) error {
	if preExecFn == nil {
		return nil
	}

	for _, pkg := range b.pkgs {
		if pkg.Handler.Status().Available {
			continue
		}
		if err := preExecFn(ctx, pkg); err != nil {
			return fmt.Errorf("failed to run preExecute hook for the package: %s: %w", pkg.PackageID, err)
		}
	}

	// Regenerate the build plan after (possibly) updated the packages' availability.
	*b = *NewExecutionPlan(b.pkgs)
	return nil
}

// Execute executes packages' derivations added to the plan and all their
// dependencies. All packages will be dereferenced after the build. Leave
// it to the user to decide those of which packages will be used at the
// runtime. There may/ be a chance that a package is removed during the short
// amount of time. But since IncRef will update the last accessed timestam,
// this is highly unlikely. And even if it's happened, we can retry the process.
func (b *ExecutionPlan) Execute(ctx context.Context, tempDir string, execFn Executor) (err error) {
	var cleanupFuncs []func() error
	defer func() {
		for _, f := range cleanupFuncs {
			err = errors.Join(err, f())
		}
	}()

	for _, pkg := range b.pkgs {
		// If package has been made available, we don't need to build it again.
		// But we still need to refer the package since its content may be used by others.
		if st := pkg.Handler.Status(); st.Available {
			if err := pkg.Handler.IncRef(); err != nil {
				return fmt.Errorf("failed to reference the package: %s: %w", pkg.PackageID, err)
			}
			cleanupFuncs = append(cleanupFuncs, pkg.Handler.DecRef)
			continue
		}

		if err := pkg.Handler.Build(func() error {
			if err := dumpProto(pkg.Action, pkg.Handler.LoggingDirectory(), "action.pb"); err != nil {
				return err
			}
			if err := dumpProto(pkg.Derivation, pkg.Handler.LoggingDirectory(), "derivation.pb"); err != nil {
				return err
			}

			logging.Infof(ctx, "build package %s", pkg.PackageID)
			d, err := os.MkdirTemp(tempDir, fmt.Sprintf("%s-", pkg.PackageID))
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
			if err := execFn(ectx, pkg.Derivation); err != nil {
				logging.Errorf(ctx, "\n%s\n", out.String())
				return err
			}
			logging.Debugf(ctx, "\n%s", out.String())
			return nil
		}); err != nil {
			return fmt.Errorf("failed to build package: %s: %w", pkg.PackageID, err)
		}
		if err := pkg.Handler.IncRef(); err != nil {
			return fmt.Errorf("failed to reference the package: %s: %w", pkg.PackageID, err)
		}
		cleanupFuncs = append(cleanupFuncs, pkg.Handler.DecRef)
	}

	return
}

func dumpProto(m protoreflect.ProtoMessage, dir, name string) error {
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, name))
	defer f.Close()
	b, err := prototext.MarshalOptions{Multiline: true}.Marshal(m)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		return err
	}
	return nil
}

type Builder struct {
	platforms generators.Platforms
	packages  core.PackageManager
	processor *actions.ActionProcessor
}

func NewBuilder(plats generators.Platforms, pm core.PackageManager) *Builder {
	return &Builder{
		platforms: plats,
		packages:  pm,
		processor: actions.NewActionProcessor(plats.Build.String(), pm),
	}
}

func (b *Builder) Generate(ctx context.Context, gs []generators.Generator) ([]*core.Action, error) {
	var acts []*core.Action
	gctx := &generators.Context{
		Platforms: b.platforms,
		Context:   ctx,
	}
	for _, g := range gs {
		a, err := g.Generate(gctx)
		if err != nil {
			return nil, err
		}

		acts = append(acts, a)
	}

	return acts, nil
}

func (b *Builder) Process(ctx context.Context, acts []*core.Action) ([]actions.Package, error) {
	var pkgs []actions.Package
	for _, a := range acts {
		pkg, err := b.processor.Process(a)
		if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs, nil
}
