// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"infra/libs/cipkg"
)

const ImportBuilder = BuiltinBuilderPrefix + "import"

type Import struct {
	Name       string
	Path       string
	Executable bool
}

func (i *Import) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, error) {
	s, err := json.Marshal(i)
	if err != nil {
		return cipkg.Derivation{}, fmt.Errorf("failed to encode import: %#v: %w", i, err)
	}
	return cipkg.Derivation{
		Name:    i.Name,
		Builder: ImportBuilder,
		Args:    []string{string(s)},
	}, nil
}

func importFromHost(ctx context.Context, cmd *exec.Cmd) error {
	// cmd.Args = ["builtin:cipdEnsure", Import{...}]
	if len(cmd.Args) != 2 {
		return fmt.Errorf("invalid arguments: %v", cmd.Args)
	}
	out := GetEnv("out", cmd.Env)

	var i Import
	if err := json.Unmarshal([]byte(cmd.Args[1]), &i); err != nil {
		return fmt.Errorf("failed to decode import: %#v: %w", cmd.Args[1], err)
	}
	base := filepath.Base(i.Path)
	if i.Executable {
		// TODO: For windows we need to create an bat file instead for dll searching
		filepath.Join("bin", base)
	}
	log.Fatalln(i.Path, filepath.Join(out, base))
	if err := os.Symlink(i.Path, filepath.Join(out, base)); err != nil {
		return fmt.Errorf("failed to symlink import: %#v: %w", i, err)
	}
	return nil
}

var importFromPathMap = make(map[string]struct {
	g   cipkg.Generator
	err error
})

// FromHost(bin) is a wrapper for builtins.Import generator. It finds binaries
// in the PATH environment and caches the result.
func FromPath(bin string) (cipkg.Generator, error) {
	ret, ok := importFromPathMap[bin]
	if ok {
		return ret.g, ret.err
	}

	ret.g, ret.err = func() (cipkg.Generator, error) {
		path, err := exec.LookPath(bin)
		if err != nil {
			return nil, fmt.Errorf("failed to find binary: %s: %w", bin, err)
		}
		return &Import{
			Name:       bin,
			Path:       path,
			Executable: true,
		}, nil
	}()

	importFromPathMap[bin] = ret
	return ret.g, ret.err
}
