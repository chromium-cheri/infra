// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"context"
	"io/fs"
	"path/filepath"
	"runtime"
	"testing"

	"infra/libs/cipkg_new/core"
	"infra/libs/cipkg_new/testutils"

	. "github.com/smartystreets/goconvey/convey"
)

func fromSlash(path string) string {
	if runtime.GOOS == "windows" {
		return "c:" + filepath.FromSlash(path)
	}
	return filepath.FromSlash(path)
}

func TestImport(t *testing.T) {
	Convey("Test import", t, func() {
		ctx := &Context{
			Context: context.Background(),
		}

		g := ImportTargets{
			Targets: map[string]ImportTarget{
				"test1":                         {Source: fromSlash("/path/to/host1")},
				filepath.FromSlash("dir/test2"): {Source: fromSlash("/path/to/host2"), Version: "v2"},
			},
		}
		a, err := g.Generate(ctx)
		So(err, ShouldBeNil)

		imports := testutils.Assert[*core.Action_Copy](t, a.Spec)
		So(imports.Copy.Files, ShouldResemble, map[string]*core.Action_FilesCopy_Source{
			"test1": {
				Content: &core.Action_FilesCopy_Source_Local_{
					Local: &core.Action_FilesCopy_Source_Local{Path: fromSlash("/path/to/host1")},
				},
				Mode: uint32(fs.ModeSymlink),
			},
			filepath.FromSlash("dir/test2"): {
				Content: &core.Action_FilesCopy_Source_Local_{
					Local: &core.Action_FilesCopy_Source_Local{Path: fromSlash("/path/to/host2"), Version: "v2"},
				},
				Mode: uint32(fs.ModeSymlink),
			},
			filepath.FromSlash("build-support/base_import.stamp"): {
				Content: &core.Action_FilesCopy_Source_Raw{},
				Mode:    0o666,
			},
		})
	})
}
