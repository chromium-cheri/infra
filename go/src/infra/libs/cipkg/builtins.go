// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cipkg

import (
	"fmt"
	"os/exec"
	"path"
	"path/filepath"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/builtins"
)

type MetadataGenerator[G builds.Generator] struct {
	Metadata  PackageMetadata
	Generator G
}

func (g MetadataGenerator[G]) Generate(ctx *builds.BuildContext) (actions.Action, error) {
	a, err := g.Generator.Generate(ctx)
	if err != nil {
		return nil, err
	}
	return actions.WithMetadata(g.Metadata, a), nil
}

type FetchURLs = MetadataGenerator[builtins.FetchURLs]
type ImportTargets = MetadataGenerator[builtins.ImportTargets]
type CopyFiles = MetadataGenerator[builtins.CopyFiles]
type CIPDExport = MetadataGenerator[builtins.CIPDExport]

var importFromPathMap = make(map[string]struct {
	target *builtins.ImportTarget
	err    error
})

// FindBinaryFunc should return a path for the provided binary name.
// e.g. exec.LookPath searches the binary in the PATH.
type FindBinaryFunc func(bin string) (path string, err error)

// FromPathBatch(...) is a wrapper for builtins.Import generator. It finds
// binaries using finder func and caches the result based on the name. if
// finder is nil, binaries will be searched from the PATH environment.
func FromPathBatch(name string, finder FindBinaryFunc, bins ...string) (ImportTargets, error) {
	if finder == nil {
		finder = exec.LookPath
	}

	i := builtins.ImportTargets{}
	for _, bin := range bins {
		ret, ok := importFromPathMap[bin]
		if !ok {
			ret.target, ret.err = func() (*builtins.ImportTarget, error) {
				bpath, err := finder(bin)
				if err != nil {
					return nil, fmt.Errorf("failed to find binary: %s: %w", bin, err)
				}
				return &builtins.ImportTarget{Source: bpath}, nil
			}()

			importFromPathMap[bin] = ret
		}

		if ret.err != nil {
			return ImportTargets{}, ret.err
		}
		i[path.Join("bin", filepath.Base(ret.target.Source))] = *ret.target
	}

	return ImportTargets{
		Metadata:  PackageMetadata{Name: name},
		Generator: i,
	}, nil
}
