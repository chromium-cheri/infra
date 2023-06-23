// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"testing"

	"infra/tools/pkgbuild/pkg/spec"
	"infra/tools/pkgbuild/pkg/stdenv"

	"infra/libs/cipkg_new/base"
	"infra/libs/cipkg_new/base/actions"
	"infra/libs/cipkg_new/base/generators"
	"infra/libs/cipkg_new/core"
	"infra/libs/cipkg_new/testutils"

	. "github.com/smartystreets/goconvey/convey"
	"github.com/spf13/afero"
	"go.chromium.org/luci/cipd/client/cipd/platform"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/common/system/environ"
)

//go:embed tests
var tests embed.FS

func getEnv(d *core.Derivation, k string) string {
	return environ.New(d.Env).Get(k)
}

func onePkg(pkgs []actions.Package) actions.Package {
	So(pkgs, ShouldHaveLength, 1)
	return pkgs[0]
}

func initStdenv(build generators.Platform) {
	So(stdenv.Init(&stdenv.Config{
		XcodeDeveloper: &generators.ImportTargets{
			Metadata: &core.Action_Metadata{Name: "xcode_import"},
		},
		WinSDK: &generators.ImportTargets{
			Metadata: &core.Action_Metadata{Name: "winsdk_files"},
		},
		FindBinary: func(bin string) (string, error) {
			// We don't need to import binaries from host.
			return filepath.FromSlash(fmt.Sprintf("//bin/%s", bin)), nil
		},
		BuildPlatform: build,
	}), ShouldBeNil)
}

func TestBuildPackagesFromSpec(t *testing.T) {
	ctx := gologger.StdConfig.Use(context.Background())
	ctx = logging.SetLevel(ctx, logging.Error)

	Convey("From spec", t, func() {
		tempBase := t.TempDir()
		buildTemp := filepath.Join(tempBase, "build")
		specs := filepath.Join(tempBase, "specs")
		testutils.CopyFS(tests, afero.NewBasePathFs(afero.NewOsFs(), specs))

		loader, err := spec.NewSpecLoader(afero.NewOsFs(), specs, MockSpecLoaderConfig())
		if err != nil {
			t.Fatalf("failed to init spec loader: %v", err)
		}
		mockPackageManage := testutils.NewMockPackageManage(tempBase)

		Convey("Native platform", func() {
			buildPlatform := generators.CurrentPlatform()
			cipdPlatform := platform.CurrentPlatform()

			plats := generators.Platforms{
				Build:  buildPlatform,
				Host:   buildPlatform,
				Target: buildPlatform,
			}

			initStdenv(buildPlatform)
			b := &PackageBuilder{
				Packages:     mockPackageManage,
				Platforms:    plats,
				CIPDHost:     cipdPlatform,
				CIPDTarget:   cipdPlatform,
				SpecLoader:   loader,
				BuildTempDir: buildTemp,
				Builder:      base.NewBuilder(plats, mockPackageManage),

				ExecFn: func(context.Context, *base.ExecutionConfig, *core.Derivation) error { return nil },
			}

			Convey("Build ninja", func() {
				err := b.Add(ctx, "tools/ninja")
				So(err, ShouldBeNil)
				pkgs, err := b.BuildAll(ctx)
				So(err, ShouldBeNil)

				pkg := onePkg(pkgs)
				So(pkg.Action.Metadata.Name, ShouldEqual, "ninja")
				So(pkg.Derivation.Platform, ShouldEqual, buildPlatform.String())
				So(getEnv(pkg.Derivation, "_3PP_PLATFORM"), ShouldEqual, cipdPlatform)
			})

			Convey("Build go", func() {
				err := b.Add(ctx, "tools/go")
				So(err, ShouldBeNil)
				pkgs, err := b.BuildAll(ctx)
				So(err, ShouldBeNil)

				pkg := onePkg(pkgs)
				So(pkg.Action.Metadata.Name, ShouldEqual, "go")
				So(pkg.Derivation.Platform, ShouldEqual, buildPlatform.String())
				So(getEnv(pkg.Derivation, "_3PP_PLATFORM"), ShouldEqual, cipdPlatform)
			})
		})

		Convey("Cross-compile platform", func() {
			buildPlatform := generators.NewPlatform("linux", "amd64")
			hostPlatform := generators.NewPlatform("linux", "arm64")
			cipdHost := "linux-amd64"
			cipdTarget := "linux-arm64"

			plats := generators.Platforms{
				Build:  buildPlatform,
				Host:   hostPlatform,
				Target: hostPlatform,
			}

			initStdenv(buildPlatform)
			b := &PackageBuilder{
				Packages:     mockPackageManage,
				Platforms:    plats,
				CIPDHost:     cipdHost,
				CIPDTarget:   cipdTarget,
				SpecLoader:   loader,
				BuildTempDir: buildTemp,
				Builder:      base.NewBuilder(plats, mockPackageManage),

				ExecFn: func(context.Context, *base.ExecutionConfig, *core.Derivation) error { return nil },
			}

			Convey("Build packages", func() {
				err := b.Add(ctx, "tools/ninja")
				So(err, ShouldBeNil)
				pkgs, err := b.BuildAll(ctx)
				So(err, ShouldBeNil)

				pkg := onePkg(pkgs)
				So(pkg.Action.Metadata.Name, ShouldEqual, "ninja")
				So(pkg.Derivation.Platform, ShouldEqual, buildPlatform.String())
				So(getEnv(pkg.Derivation, "_3PP_PLATFORM"), ShouldEqual, cipdTarget)
			})

			// If a dependency is not available, ErrPackageNotAvailable should be the
			// inner error.
			Convey("Unavailable dependency", func() {
				err := b.Add(ctx, "tests/unavailable_depends")
				So(err, ShouldNotBeNil)
				So(err, ShouldNotEqual, spec.ErrPackageNotAvailable)
				So(errors.Is(err, spec.ErrPackageNotAvailable), ShouldBeTrue)
			})

			// If a package itself is not available, ErrPackageNotAvailable should be
			// the direct error.
			Convey("Unavailable", func() {
				err := b.Add(ctx, "tests/unavailable_arm64")
				So(err, ShouldNotBeNil)
				So(err, ShouldEqual, spec.ErrPackageNotAvailable)
			})
		})
	})
}

func TestPackageSources(t *testing.T) {
	ctx := gologger.StdConfig.Use(context.Background())
	ctx = logging.SetLevel(ctx, logging.Error)

	Convey("Package sources", t, func() {
		tempBase := t.TempDir()
		buildTemp := filepath.Join(tempBase, "build")
		specs := filepath.Join(tempBase, "specs")
		testutils.CopyFS(tests, afero.NewBasePathFs(afero.NewOsFs(), specs))

		loader, err := spec.NewSpecLoader(afero.NewOsFs(), specs, MockSpecLoaderConfig())
		if err != nil {
			t.Fatalf("failed to init spec loader: %v", err)
		}
		mockPackageManage := testutils.NewMockPackageManage(tempBase)

		Convey("Native platform", func() {
			buildPlatform := generators.NewPlatform("linux", "amd64")
			cipdPlatform := "linux-amd64"

			plats := generators.Platforms{
				Build:  buildPlatform,
				Host:   buildPlatform,
				Target: buildPlatform,
			}

			initStdenv(buildPlatform)
			b := &PackageBuilder{
				Packages:     mockPackageManage,
				Platforms:    plats,
				CIPDHost:     cipdPlatform,
				CIPDTarget:   cipdPlatform,
				SpecLoader:   loader,
				BuildTempDir: buildTemp,
				Builder:      base.NewBuilder(plats, mockPackageManage),

				ExecFn: func(context.Context, *base.ExecutionConfig, *core.Derivation) error { return nil },
			}

			Convey("Git Source", func() {
				err := b.Add(ctx, "tools/ninja")
				So(err, ShouldBeNil)
				pkgs, err := b.BuildAll(ctx)
				So(err, ShouldBeNil)

				verifySource(t, pkgs, &core.Action_Metadata{
					Name:     "ninja_source",
					CacheKey: "mock/sources/git/github.com/ninja-build/ninja?subdir=src&tag=" + url.QueryEscape("3@git-tag"),
				})
			})

			Convey("URL Source", func() {
				err := b.Add(ctx, "static_libs/curl")
				So(err, ShouldBeNil)
				pkgs, err := b.BuildAll(ctx)
				So(err, ShouldBeNil)

				verifySource(t, pkgs, &core.Action_Metadata{
					Name:     "curl_source",
					CacheKey: "mock/sources/url/static_libs/curl/" + cipdPlatform + "?tag=" + url.QueryEscape("3@7.59.0"),
				})
			})

			Convey("Script Source", func() {
				err := b.Add(ctx, "tools/go")
				So(err, ShouldBeNil)
				pkgs, err := b.BuildAll(ctx)
				So(err, ShouldBeNil)

				verifySource(t, pkgs, &core.Action_Metadata{
					Name:     "go_source",
					CacheKey: "mock/sources/script/tools/go/" + cipdPlatform + "?tag=" + url.QueryEscape("3@script-version"),
				})
			})
		})
	})
}

func verifySource(t *testing.T, pkgs []actions.Package, metadata *core.Action_Metadata) {
	t.Helper()
	const success = ""
	for _, d := range onePkg(pkgs).Dependencies {
		if testutils.ShouldEqualProto(d.Package.Action.Metadata, metadata) == success {
			return
		}
	}
	t.Fatalf("source not found: %v", metadata)
}

type MockSourceResolver struct{}

func (*MockSourceResolver) ResolveGitSource(git *spec.GitSource) (spec.GitSourceInfo, error) {
	return spec.GitSourceInfo{
		Tag:    "git-tag",
		Commit: "commit",
	}, nil
}

func (*MockSourceResolver) ResolveScriptSource(hostCipdPlatform, dir string, script *spec.ScriptSource) (spec.ScriptSourceInfo, error) {
	return spec.ScriptSourceInfo{
		Version: "script-version",
		URL:     []string{"url"},
		Name:    []string{"name"},
	}, nil
}

func MockSpecLoaderConfig() *spec.SpecLoaderConfig {
	return &spec.SpecLoaderConfig{
		CIPDPackagePrefix:     "mock",
		CIPDSourceCachePrefix: "sources",
		SourceResolver:        &MockSourceResolver{},
	}
}
