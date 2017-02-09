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
		// TODO(emso)
	})
}

func TestCreateWorker(t *testing.T) {
	Convey("Test Environment", t, func() {
		platform := "Linux"
		analyzer := "PyLint"
		config := "enable"
		selection := &tricium.Selection{
			Analyzer: analyzer,
			Platform: platform,
			Configs: []*tricium.Config{
				{
					Name:  config,
					Value: "all",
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
			// TODO(emso): cipd check
			So(w.Deadline, ShouldEqual, deadline)
		})

		Convey("Correctly creates recipe-based worker", func() {
			// TODO(emso)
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
