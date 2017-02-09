// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
)

func TestGenerate(t *testing.T) {
	Convey("Test Environment", t, func() {
		// TODO(emso)
	})
}

func TestIncludeAnalyzer(t *testing.T) {
	Convey("Test Environment", t, func() {
		Convey("No paths means analyzer is included", func() {
			ok, err := includeAnalyzer(&tricium.Analyzer{}, nil)
			So(err, ShouldBeNil)
			So(ok, ShouldBeTrue)
		})
		Convey("No file paths means analyzer is included", func() {
			ok, err := includeAnalyzer(&tricium.Analyzer{}, []string{"README.md"})
			So(err, ShouldBeNil)
			So(ok, ShouldBeTrue)
		})
		Convey("Analyzer is included when path matches filter", func() {
			ok, err := includeAnalyzer(&tricium.Analyzer{
				PathFilters: []string{"*.md"},
			}, []string{"README.md"})
			So(err, ShouldBeNil)
			So(ok, ShouldBeTrue)
		})
		Convey("Analyzer is not included when there is no match", func() {
			ok, err := includeAnalyzer(&tricium.Analyzer{
				PathFilters: []string{"*.md"},
			}, []string{"file.cpp"})
			So(err, ShouldBeNil)
			So(ok, ShouldBeFalse)
		})
	})
}

func TestCreateWorker(t *testing.T) {
	Convey("Test Environment", t, func() {
		platform := "Linux"
		analyzer := "PyLint"
		config := "enable"
		configValue := "all"
		selection := &tricium.Selection{
			Analyzer: analyzer,
			Platform: platform,
			Configs: []*tricium.Config{
				{
					Name:  config,
					Value: configValue,
				},
			},
		}
		dimension := "pool:Default"
		sc := &tricium.ServiceConfig{
			Platforms: []*tricium.Platform{
				{
					Name:       platform,
					Dimensions: []string{dimension},
				},
			},
			RecipePackages: []*tricium.CipdPackage{
				{
					PackageName: "infra/tools/luci/kitchen",
					Path:        ".",
					Version:     "git_revision:e6b225b4b008e57014021ad2c2e92b5e3f499438",
				},
			},
			RecipeCmd: &tricium.Cmd{
				Exec: "kitchen",
				Args: []string{
					"cook",
				},
			},
		}
		deadline := int32(120)
		Convey("Correctly creates cmd-based worker", func() {
			a := &tricium.Analyzer{
				Name:       analyzer,
				Needs:      tricium.Data_FILES,
				Provides:   tricium.Data_RESULTS,
				ConfigDefs: []*tricium.ConfigDef{{Name: config}},
				Impls: []*tricium.Impl{
					{
						Platforms: []string{platform},
						CipdPackages: []*tricium.CipdPackage{
							{
								PackageName: "package",
								Path:        "path/to/folder",
								Version:     "git-revision:abcdefg",
							},
						},
						Cmd: &tricium.Cmd{
							Exec: "pylint",
						},
						Deadline: deadline,
					},
				},
			}
			w, err := createWorker(selection, sc, a)
			So(err, ShouldBeNil)
			So(w.Name, ShouldEqual, fmt.Sprintf("%s_%s", analyzer, platform))
			So(w.Needs, ShouldEqual, a.Needs)
			So(w.Provides, ShouldEqual, a.Provides)
			So(w.Platform, ShouldEqual, platform)
			So(len(w.Dimensions), ShouldEqual, 1)
			So(w.Dimensions[0], ShouldEqual, dimension)
			So(len(w.CipdPackages), ShouldEqual, 1)
			So(w.Deadline, ShouldEqual, deadline)
			So(len(w.Cmd.Args), ShouldEqual, 2)
			So(w.Cmd.Args[0], ShouldEqual, fmt.Sprintf("--%s", config))
			So(w.Cmd.Args[1], ShouldEqual, configValue)
		})

		Convey("Correctly creates recipe-based worker", func() {
			recipe := "recipe"
			repo := "infra-repo"
			rev := "abcdefg"
			a := &tricium.Analyzer{
				Name:       analyzer,
				Needs:      tricium.Data_FILES,
				Provides:   tricium.Data_RESULTS,
				ConfigDefs: []*tricium.ConfigDef{{Name: config}},
				Impls: []*tricium.Impl{
					{
						Platforms: []string{platform},
						CipdPackages: []*tricium.CipdPackage{
							{
								PackageName: "package",
								Path:        "path/to/folder",
								Version:     "git-revision:abcdefg",
							},
						},
						Recipe: &tricium.Recipe{
							Repository: repo,
							Path:       recipe,
							Revision:   rev,
						},
						Deadline: deadline,
					},
				},
			}
			w, err := createWorker(selection, sc, a)
			So(err, ShouldBeNil)
			So(w.Name, ShouldEqual, fmt.Sprintf("%s_%s", analyzer, platform))
			So(w.Needs, ShouldEqual, a.Needs)
			So(w.Provides, ShouldEqual, a.Provides)
			So(w.Platform, ShouldEqual, platform)
			So(len(w.Dimensions), ShouldEqual, 1)
			So(w.Dimensions[0], ShouldEqual, dimension)
			So(len(w.CipdPackages), ShouldEqual, 2)
			So(w.Deadline, ShouldEqual, deadline)
			// kitchen cook --recipe ... --repository ... --revision ... --properties {config:configValue}
			So(w.Cmd.Exec, ShouldEqual, "kitchen")
			So(len(w.Cmd.Args), ShouldEqual, 9)
			So(w.Cmd.Args[0], ShouldEqual, "cook")
			So(w.Cmd.Args[1], ShouldEqual, "--recipe")
			So(w.Cmd.Args[2], ShouldEqual, recipe)
			So(w.Cmd.Args[3], ShouldEqual, "--repository")
			So(w.Cmd.Args[4], ShouldEqual, repo)
			So(w.Cmd.Args[5], ShouldEqual, "--revision")
			So(w.Cmd.Args[6], ShouldEqual, rev)
			So(w.Cmd.Args[7], ShouldEqual, "--properties")
			So(w.Cmd.Args[8], ShouldEqual, fmt.Sprintf("{\"%s\": \"%s\",}", config, configValue))
		})
	})
}

func TestResolveSuccessorWorkers(t *testing.T) {
	Convey("Test Environment", t, func() {
		linux := "Linux"
		win := "Windows"
		fiLinux := "FileIsolator_Linux"
		pyLinux := "PyLint_Linux"
		ciLinux := "ClangIsolator_Linux"
		ciWin := "ClangIsolator_Win"
		ctLinux := "ClangTidy_Linux"
		ctWin := "ClangTidy_Win"
		Convey("Connects simple data types correctly", func() {
			w := []*admin.Worker{
				{
					Name:     fiLinux,
					Needs:    tricium.Data_GIT_FILE_DETAILS,
					Provides: tricium.Data_FILES,
					Platform: linux,
				},
				{
					Name:     pyLinux,
					Needs:    tricium.Data_FILES,
					Provides: tricium.Data_RESULTS,
					Platform: linux,
				},
			}
			resolveSuccessorWorkers(w)
			So(len(w[0].Next), ShouldEqual, 1)
			So(w[0].Next[0], ShouldEqual, pyLinux)
		})
		Convey("Connects platform types correctly", func() {
			w := []*admin.Worker{
				{
					Name:     fiLinux,
					Needs:    tricium.Data_GIT_FILE_DETAILS,
					Provides: tricium.Data_FILES,
					Platform: linux,
				},
				{
					Name:     ciLinux,
					Needs:    tricium.Data_FILES,
					Provides: tricium.Data_CLANG_DETAILS_PLATFORM,
					Platform: linux,
				},
				{
					Name:     ciWin,
					Needs:    tricium.Data_FILES,
					Provides: tricium.Data_CLANG_DETAILS_PLATFORM,
					Platform: win,
				},
				{
					Name:     ctLinux,
					Needs:    tricium.Data_CLANG_DETAILS_PLATFORM,
					Provides: tricium.Data_RESULTS_PLATFORM,
					Platform: linux,
				},
				{
					Name:     ctWin,
					Needs:    tricium.Data_CLANG_DETAILS_PLATFORM,
					Provides: tricium.Data_RESULTS_PLATFORM,
					Platform: win,
				},
			}
			resolveSuccessorWorkers(w)
			// fi_liux -> ci_linux -> ct_linux
			//         -> ci_win -> ct_win
			So(len(w[0].Next), ShouldEqual, 2) // fi_linux
			So(w[0].Next[0], ShouldEqual, ciLinux)
			So(w[0].Next[1], ShouldEqual, ciWin)
			So(len(w[1].Next), ShouldEqual, 1) // ci_linux
			So(w[1].Next[0], ShouldEqual, ctLinux)
			So(len(w[2].Next), ShouldEqual, 1) // ci_win
			So(w[2].Next[0], ShouldEqual, ctWin)
			So(len(w[3].Next), ShouldEqual, 0) // ct_linux
			So(len(w[4].Next), ShouldEqual, 0) // ct_win
		})
	})
}
