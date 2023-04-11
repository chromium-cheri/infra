// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"crypto"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"
)

type ImportTarget struct {
	Source  string
	Version string
}

func (t *ImportTarget) fixed() string {
	if t.Version != "" {
		return fmt.Sprintf("import:version:%s", t.Version)
	}
	return fmt.Sprintf("import:source:%s", t.Source)
}

// Import is used to import file/directory from host environment. The builder
// itself won't detect the change of the imported file/directory. A version
// string should be generated to indicate the change if it matters.
type ImportTargets map[string]ImportTarget

func (i ImportTargets) Generate(ctx *builds.BuildContext) (actions.Action, error) {
	hashFS := fsutils.NewMemFS()
	mfs := fsutils.NewMemFS()
	for name, t := range i {
		name = path.Clean(name)
		fixed := t.fixed()

		if err := hashFS.Add(fsutils.FileData{
			Name: name,
			Size: int64(len(fixed)),
		}.ToFSFile(strings.NewReader(fixed))); err != nil {
			return nil, err
		}

		if err := mfs.Add(fsutils.FileData{
			Name:    name,
			Mode:    fs.ModeSymlink,
			Symlink: t.Source,
		}.ToFSFile(nil)); err != nil {
			return nil, err
		}
	}

	// Stamp for indicating imported packages. This helps docker removing imported
	// binaries from PATH since they are not available inside the container.
	stamp := fsutils.FileData{
		Name: "build-support/builtin_import.stamp",
	}.ToFSFile(strings.NewReader(""))
	if err := hashFS.Add(stamp); err != nil {
		return nil, err
	}
	if err := mfs.Add(stamp); err != nil {
		return nil, err
	}

	hf := crypto.SHA256
	h := hf.New()
	if err := getHashFromFS(hashFS, false, h); err != nil {
		return nil, err
	}
	fixed := fmt.Sprintf("import:%s:%x", hf, h.Sum(nil))

	actions.StoreOutput(fixed, mfs)

	return &actions.Files{
		FixedOutput: fixed,
	}, nil
}
