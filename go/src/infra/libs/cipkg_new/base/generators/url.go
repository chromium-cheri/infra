// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"crypto"
	"fmt"
	"infra/libs/cipkg_new/base/actions"
	"infra/libs/cipkg_new/core"
	"io/fs"
	"path"
)

type FetchURL struct {
	URL           string
	Mode          fs.FileMode
	HashAlgorithm crypto.Hash
	HashValue     string
}

// FetchURLs downloads files from servers.
type FetchURLs struct {
	Metadata *core.Action_Metadata
	URLs     map[string]FetchURL
}

func (f *FetchURLs) Generate(ctx *Context) (*core.Action, error) {
	deps := []*core.Action_Dependency{actions.ReexecDependency()}

	// Generate seperate action for every url.
	files := make(map[string]*core.Action_FilesCopy_File)
	for k, v := range f.URLs {
		name := fmt.Sprintf("%s_%d", path.Base(k), len(deps))
		var algo string
		if v.HashAlgorithm != 0 {
			algo = v.HashAlgorithm.String()
		}
		deps = append(deps, &core.Action_Dependency{
			Action: &core.Action{
				Metadata: &core.Action_Metadata{Name: name},
				Spec: &core.Action_Url{
					Url: &core.Action_URLFetch{
						Url:           v.URL,
						HashAlgorithm: algo,
						HashValue:     v.HashValue,
					},
				},
			},
			Runtime: false,
		})

		m := v.Mode
		if m == 0 {
			m = 0o666
		}
		files[k] = &core.Action_FilesCopy_File{
			Content: &core.Action_FilesCopy_File_Ref{
				Ref: fmt.Sprintf("file://%s/file", name),
			},
			Mode: uint32(m),
		}
	}

	return &core.Action{
		Metadata: f.Metadata,
		Deps:     deps,
		Spec: &core.Action_Copy{
			Copy: &core.Action_FilesCopy{
				Files: files,
			},
		},
	}, nil
}
