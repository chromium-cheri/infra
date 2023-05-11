// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"testing"

	"infra/libs/cipkg_new/core"
	"infra/libs/cipkg_new/testutils"

	. "github.com/smartystreets/goconvey/convey"
)

//go:embed embed.go embed_test.go
var embeddedFilesTestEmbed embed.FS
var embeddedFilesTestGen = InitEmbeddedFS(
	&core.Action_Metadata{Name: "embedded_files_test"},
	embeddedFilesTestEmbed,
).WithModeOverride(func(info fs.FileInfo) (fs.FileMode, error) {
	if info.Name() == "embed.go" {
		return fs.ModePerm, nil
	}
	return 0o666, nil
})

func TestEmbeddedFiles(t *testing.T) {
	Convey("Test embedded files", t, func() {
		ctx := &Context{
			Context: context.Background(),
		}

		a, err := embeddedFilesTestGen.Generate(ctx)
		So(err, ShouldBeNil)

		embedFiles := testutils.Assert[*core.Action_Copy](t, a.Spec)
		So(embedFiles.Copy.Files, ShouldResemble, map[string]*core.Action_FilesCopy_File{
			"embed.go": {
				Content: &core.Action_FilesCopy_File_Ref{
					Ref: fmt.Sprintf("embed://%s/embed.go", embeddedFilesTestGen.ref),
				},
				Mode: 0o777,
			},
			"embed_test.go": {
				Content: &core.Action_FilesCopy_File_Ref{
					Ref: fmt.Sprintf("embed://%s/embed_test.go", embeddedFilesTestGen.ref),
				},
				Mode: 0o666,
			},
		})
	})
}
