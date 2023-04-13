// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testutils

import (
	"fmt"
	"path"
	"time"

	"infra/libs/cipkg"
	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
)

// Testing utilities for mocking common cipkg interfaces.

// MockBuild is used as the build function for utilities.Builder.
// MockBuild.Build can be passed to Builder.BuildAll for collecting packages'
// information.
type MockBuild struct {
	Packages []builds.Package
}

func NewMockBuild() *MockBuild {
	return &MockBuild{
		Packages: make([]builds.Package, 0),
	}
}

func (b *MockBuild) Build(p builds.Package) (actions.Derivation, error) {
	b.Packages = append(b.Packages, p)
	return actions.Derivation{}, nil
}
func (b *MockBuild) Reset() { b.Packages = b.Packages[:0] }

// MockStorage and MockPackage implements cipkg.Storage interface. It stores
// metadata and derivation in the memory. It doesn't allocate any "real" storage
// in the filesystem.
type MockPackageManager struct {
	pkgs map[string]builds.Package
}

func NewMockPackageManage() builds.PackageManager {
	return &MockPackageManager{
		pkgs: make(map[string]builds.Package),
	}
}

func (pm *MockPackageManager) Get(id string) builds.Package { return pm.pkgs[id] }
func (pm *MockPackageManager) Add(a actions.Action) builds.Package {
	id := actions.GetID(a)
	pkg := &MockPackage{
		id:        id,
		action:    a,
		available: false,
	}
	pm.pkgs[id] = pkg
	return pkg
}

type MockPackage struct {
	id        string
	action    actions.Action
	available bool

	lastUsed time.Time
	ref      int
}

func (p *MockPackage) Name() string {
	if m, ok := p.action.(*actions.Metadata[cipkg.PackageMetadata]); ok {
		return m.Data().Name
	}
	return p.id
}
func (p *MockPackage) ID() string             { return p.id }
func (p *MockPackage) Action() actions.Action { return p.action }
func (p *MockPackage) Directory() string      { return path.Join("parent", p.ID()) }
func (p *MockPackage) Dependencies() []string { return p.action.GetInputs() }

func (p *MockPackage) Build(f func(builds.Package) (actions.Derivation, error)) error {
	if _, err := f(p); err != nil {
		return err
	}
	p.available = true
	return nil
}

func (p *MockPackage) TryRemove() (ok bool, err error) {
	if !p.available || p.ref != 0 {
		return false, nil
	}
	p.available = false
	return true, nil
}

func (p *MockPackage) Status() builds.PackageStatus {
	return builds.PackageStatus{
		Available: p.available,
		LastUsed:  p.lastUsed,
	}
}

func (p *MockPackage) IncRef() error {
	p.ref += 1
	p.lastUsed = time.Now()
	return nil
}

func (p *MockPackage) DecRef() error {
	if p.ref == 0 {
		return fmt.Errorf("no reference to the package")
	}
	p.ref -= 1
	return nil
}
