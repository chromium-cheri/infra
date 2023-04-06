// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"crypto"
	"fmt"
	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"io/fs"
)

var (
	copyFilesHashMap       = make(map[string]*CopyFiles)
	copyFilesHashAlgorithm = crypto.SHA256
)

// CopyFiles copies files to the output.
type CopyFiles struct {
	Files fs.FS

	// By default, hash will be calculated for files as version. Manually
	// assigning the version means users are responsible for updating the
	// version when files changed.
	Version string
}

func (i CopyFiles) Generate(ctx *builds.BuildContext) (actions.Action, error) {
	fixed := i.Version
	if fixed == "" {
		hf := crypto.SHA256
		h := hf.New()
		if err := getHashFromFS(i.Files, true, h); err != nil {
			return nil, err
		}
		fixed = fmt.Sprintf("copy:%s:%x", hf, h.Sum(nil))
	}

	actions.StoreOutput(fixed, i.Files)

	return &actions.Files{
		FollowSymlinks: true,
		FixedOutput:    fixed,
	}, nil
}
