// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"fmt"
	"io/fs"
	"net/url"
	"path"

	"infra/libs/cipkg_new/base/actions"
	"infra/libs/cipkg_new/core"
)

type ImportTarget struct {
	Source  string
	Version string
	Mode    fs.FileMode
}

// Import is used to import file/directory from host environment. The builder
// itself won't detect the change of the imported file/directory. A version
// string should be generated to indicate the change if it matters.
type ImportTargets struct {
	Metadata *core.Action_Metadata
	Targets  map[string]ImportTarget
}

func (i *ImportTargets) Generate(ctx *Context) (*core.Action, error) {
	files := make(map[string]*core.Action_FilesCopy_File)
	for k, v := range i.Targets {
		if !path.IsAbs(v.Source) {
			return nil, fmt.Errorf("import target source must be absolute path: %s", v.Source)
		}

		// By default, create a symlink for the target.
		m := v.Mode
		if m == 0 {
			m = fs.ModeSymlink
		}
		files[k] = &core.Action_FilesCopy_File{
			Content: &core.Action_FilesCopy_File_Ref{
				Ref: fmt.Sprintf("file://%s?v=%s", v.Source, url.QueryEscape(v.Version)),
			},
			Mode: uint32(m),
		}
	}

	return &core.Action{
		Metadata: i.Metadata,
		Deps:     []*core.Action_Dependency{actions.ReexecDependency()},
		Spec: &core.Action_Copy{
			Copy: &core.Action_FilesCopy{
				Files: files,
			},
		},
	}, nil
}
