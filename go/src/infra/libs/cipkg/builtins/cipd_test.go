// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"testing"
	"time"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/cipd/client/cipd/ensure"
)

func TestCIPDExport(t *testing.T) {
	Convey("Test execute copy", t, func() {
		bctx := &builds.BuildContext{
			Context:  context.Background(),
			Packages: NewMockPackageManage(),
		}

		dst := fsutils.NewAferoMemMapFs()
		ectx := &actions.ExecutionContext{
			OutputDir: "out",
			Context:   context.WithValue(context.Background(), actions.TargetFSKey, dst),

			Stdout: os.Stdout,
			Stderr: os.Stderr,
		}

		Convey("Test cipd export", func() {
			a, err := CIPDExport{
				Ensure: ensure.File{
					PackagesBySubdir: map[string]ensure.PackageSlice{
						"": {
							{PackageTemplate: "infra/3pp/tools/git", UnresolvedVersion: "version:2@2.36.1.chromium.8"},
						},
					},
				},
			}.Generate(bctx)
			So(err, ShouldBeNil)

			// We can't execute the action until we can mock exec. Only generate
			// the ensure file.
			deps := a.GetInputs()
			So(deps, ShouldHaveLength, 1)
			ef := bctx.Packages.Get(deps[0])

			// Verify cipd export command is pointing to the ensure file.
			So(a.(*actions.Command).Args, ShouldContain, path.Join(ef.Directory(), "ensure_file.txt"))

			_, err = actions.Execute(ectx, ef.Action())
			So(err, ShouldBeNil)

			{
				f, err := dst.Open("out/ensure_file.txt")
				So(err, ShouldBeNil)
				b, err := io.ReadAll(f)
				So(err, ShouldBeNil)
				So(string(b), ShouldEqual, "infra/3pp/tools/git  version:2@2.36.1.chromium.8\n")
				info, err := f.Stat()
				So(err, ShouldBeNil)
				So(info.Mode().Perm(), ShouldEqual, 0o777)
			}
		})
	})
}

// These are almost same as the MockBuild in cipkg/testutils to break the cycle
// dependencies on PackageMetadata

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

func (p *MockPackage) Name() string           { return p.id }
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
