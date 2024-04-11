// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"go.chromium.org/luci/cipkg/base/actions"
	"go.chromium.org/luci/cipkg/core"
	"go.chromium.org/luci/luciexe/build"
)

type SubstepFn func(ctx context.Context, root *build.Step) error

// RootStep manages lifetime of root step
type RootStep struct {
	id      string
	substep chan SubstepFn

	err   error
	ended chan struct{}
}

func NewRootStep(ctx context.Context, name, id string) *RootStep {
	r := &RootStep{
		id:      id,
		substep: make(chan SubstepFn),

		ended: make(chan struct{}),
	}
	go r.runRoot(ctx, name)

	return r
}

func (r *RootStep) ID() string { return r.id }

func (r *RootStep) runRoot(ctx context.Context, name string) {
	defer close(r.ended)

	s, ctx := build.StartStep(ctx, name)
	defer s.End(r.err)

	for sub := range r.substep {
		r.err = errors.Join(r.err, sub(ctx, s))
	}
}

func (r *RootStep) IsEnded() bool {
	select {
	case <-r.ended:
		return true
	default:
		return false
	}
}

func (r *RootStep) RunSubstep(ctx context.Context, sub SubstepFn) error {
	if r.IsEnded() {
		return fmt.Errorf("root step ended")
	}

	done := make(chan error)
	r.substep <- func(ctx context.Context, root *build.Step) error {
		err := sub(ctx, root)
		done <- err
		return err
	}

	// Either current context or RootStep is canceled/finished.
	select {
	case <-ctx.Done():
		return fmt.Errorf("sub step cancled")
	case err := <-done:
		return err
	}
}

func (r *RootStep) Err() error {
	return r.err
}

func (r *RootStep) End() {
	if r.IsEnded() {
		return
	}

	close(r.substep)
	<-r.ended
}

func runStepCommand(ctx context.Context, cmd *exec.Cmd) (err error) {
	s, _ := build.StartStep(ctx, fmt.Sprintf("run command: %s", cmd.Args))
	defer s.End(err)
	stepOutput := s.Log("stdout")

	if cmd.Stdout == nil {
		cmd.Stdout = stepOutput
	} else {
		cmd.Stdout = io.MultiWriter(cmd.Stdout, stepOutput)
	}

	if cmd.Stderr == nil {
		cmd.Stderr = stepOutput
	} else {
		cmd.Stderr = io.MultiWriter(cmd.Stderr, stepOutput)
	}

	fmt.Fprintf(s.Log("execution details"), "%#v\n", cmd)

	err = cmd.Run()
	return
}

type RootSteps map[string]*RootStep

// NewRootSteps creates RootSteps for managing a lookup table for root steps in
// luciexe. This can be updated by preExecFn and used by execFn to group
// derivation execution by root steps.
func NewRootSteps() RootSteps {
	return make(RootSteps)
}

func (rs RootSteps) getOrAddRoot(ctx context.Context, pkg actions.Package) *RootStep {
	root, ok := rs[pkg.DerivationID]
	if !ok {
		name := pkg.Action.Metadata.GetLuciexe().GetStepName()
		if name == "" {
			name = pkg.DerivationID
		}

		root = NewRootStep(ctx, name, pkg.DerivationID)
		rs[pkg.DerivationID] = root
	}

	return root
}

// Update sets all package's non root dependencies' root to the package's root.
func (rs RootSteps) Update(ctx context.Context, pkg actions.Package) (*RootStep, error) {
	return rs.update(ctx, pkg, rs[pkg.DerivationID])
}

func (rs RootSteps) update(ctx context.Context, pkg actions.Package, root *RootStep) (*RootStep, error) {
	if r, ok := rs[pkg.DerivationID]; ok {
		if r.ID() != pkg.DerivationID && r.ID() != root.ID() {
			return nil, fmt.Errorf("package must only belong to one root: %s, from %s and %s", pkg.DerivationID, r.ID(), root.ID())
		}
		return r, nil
	}

	if root == nil || isRootStep(pkg) {
		name := pkg.Action.Metadata.GetLuciexe().GetStepName()
		if name == "" {
			name = pkg.DerivationID
		}

		root = NewRootStep(ctx, name, pkg.DerivationID)
	}
	rs[pkg.DerivationID] = root

	for _, dep := range pkg.RuntimeDependencies {
		if _, err := rs.update(ctx, dep, root); err != nil {
			return nil, err
		}
	}

	for _, dep := range pkg.BuildDependencies {
		if _, err := rs.update(ctx, dep, root); err != nil {
			return nil, err
		}
	}

	return root, nil
}

// GetRoot returns the root step for the derivation id.
func (rs RootSteps) GetRoot(id string) *RootStep { return rs[id] }

// isRootStep returns whether a package is a root step in luciexe.
// Consider a package as a root package if it's either
// a root step with name, or
// importing from host, or
// embedded during build time.
func isRootStep(pkg actions.Package) bool {
	if pkg.Action.Metadata.GetLuciexe().GetStepName() != "" {
		return true
	}

	// 3pp specs are imported from local files but should be considered as
	// substep.
	if strings.HasSuffix(pkg.Action.Name, "_from_spec_def") {
		return false
	}

	if copy := pkg.Action.GetCopy(); copy != nil {
		for _, f := range copy.GetFiles() {
			switch f.Content.(type) {
			case *core.ActionFilesCopy_Source_Local_, *core.ActionFilesCopy_Source_Embed_, *core.ActionFilesCopy_Source_Raw:
			default:
				return false
			}
		}
		return true
	}

	return false
}
