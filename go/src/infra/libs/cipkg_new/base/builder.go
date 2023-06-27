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
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type PreExecuteHook func(ctx context.Context, pkg actions.Package) error

// ExecutionConfig includes all configs for Executor.
type ExecutionConfig struct {
	OutputDir  string
	WorkingDir string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

type Executor func(ctx context.Context, cfg *ExecutionConfig, drv *core.Derivation) error

// Execute is the default Executor which runs the command presented by the
// derivation.
func Execute(ctx context.Context, cfg *ExecutionConfig, drv *core.Derivation) error {
	cmd := exec.CommandContext(ctx, drv.Args[0], drv.Args[1:]...)
	cmd.Path = drv.Args[0]
	cmd.Dir = cfg.WorkingDir
	cmd.Stdin = cfg.Stdin
	cmd.Stdout = cfg.Stdout
	cmd.Stderr = cfg.Stderr
	cmd.Env = append([]string{
		"out=" + cfg.OutputDir,
	}, drv.Env...)
	return cmd.Run()
}

// ExecutionPlan is the plan for packages to be built by running executor.
// It will ensure all packages' dependencies added into the plan and will be
// available when the package is built.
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

// PreExecute run hooks before the plan being executed. It can make package
// available before build by e.g. fetching package from local or remote cache.
// ExecutionPlan may be updated after the PreExecute.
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
// runtime. There may be a chance that a package is removed during the short
// amount of time. But since IncRef will update the last accessed timestam,
// this is highly unlikely. And even if it's happened, we can retry the process.
func (b *ExecutionPlan) Execute(ctx context.Context, tempDir string, execFn Executor) (err error) {
	var built []actions.Package
	defer func() {
		for _, pkg := range built {
			err = errors.Join(err, pkg.Handler.DecRef())
		}
	}()

	for _, pkg := range b.pkgs {
		// If package has been made available, we don't need to build it again.
		// But we still need to refer the package since its content may be used by others.
		if st := pkg.Handler.Status(); st.Available {
			if err := pkg.Handler.IncRef(); err != nil {
				return fmt.Errorf("failed to reference the package: %s: %w", pkg.PackageID, err)
			}
			built = append(built, pkg)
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
			cfg := &ExecutionConfig{
				OutputDir:  pkg.Handler.OutputDirectory(),
				WorkingDir: d,
				Stdout:     &out,
				Stderr:     &out,
			}
			if err := execFn(ctx, cfg, pkg.Derivation); err != nil {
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
		built = append(built, pkg)
	}

	return
}

func dumpProto(m protoreflect.ProtoMessage, dir, name string) error {
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	f, err := os.Create(filepath.Join(dir, name))
	defer f.Close()
	b, err := protojson.MarshalOptions{Multiline: true}.Marshal(m)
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

// Generate converts generators to actions.
func (b *Builder) Generate(ctx context.Context, gs []generators.Generator) ([]*core.Action, error) {
	var acts []*core.Action
	for _, g := range gs {
		a, err := g.Generate(ctx, b.platforms)
		if err != nil {
			return nil, err
		}

		acts = append(acts, a)
	}

	return acts, nil
}

// Process converts actions to pacakges with derivation.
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
