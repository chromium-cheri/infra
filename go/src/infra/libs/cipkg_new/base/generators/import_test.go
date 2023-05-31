// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"context"
	"infra/libs/cipkg_new/core"
	"infra/libs/cipkg_new/testutils"
	"io/fs"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestImport(t *testing.T) {
	Convey("Test import", t, func() {
		ctx := &Context{
			Context: context.Background(),
		}

		g := ImportTargets{
			Targets: map[string]ImportTarget{
				"test1":                       {Source: "/path/to/host1"},
				filepath.Join("dir", "test2"): {Source: "/path/to/host2", Version: "v2"},
			},
		}
		a, err := g.Generate(ctx)
		So(err, ShouldBeNil)

		imports := testutils.Assert[*core.Action_Copy](t, a.Spec)
		So(imports.Copy.Files, ShouldResemble, map[string]*core.Action_FilesCopy_Source{
			"test1": {
				Content: &core.Action_FilesCopy_Source_Local_{
					Local: &core.Action_FilesCopy_Source_Local{Path: "/path/to/host1"},
				},
				Mode: uint32(fs.ModeSymlink),
			},
			filepath.Join("dir", "test2"): {
				Content: &core.Action_FilesCopy_Source_Local_{
					Local: &core.Action_FilesCopy_Source_Local{Path: "/path/to/host2", Version: "v2"},
				},
				Mode: uint32(fs.ModeSymlink),
			},
			filepath.Join("build-support", "base_import.stamp"): {
				Content: &core.Action_FilesCopy_Source_Raw{},
				Mode:    0o666,
			},
		})
	})
}
