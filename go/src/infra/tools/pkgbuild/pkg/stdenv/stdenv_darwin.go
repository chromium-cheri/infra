// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stdenv

import (
	"embed"
	"io/fs"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"
)

var (
	//go:embed resources/setup_default.py
	//go:embed resources/bin/nproc
	//go:embed resources/bin/python
	setupFiles embed.FS
	setup      cipkg.Generator
)

func init() {
	files, err := fs.Sub(setupFiles, "resources")
	if err != nil {
		panic(err)
	}
	setup = &builtins.CopyFiles{
		Name:  "setup",
		Files: files,
	}
}

func (g *Generator) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, cipkg.PackageMetadata, error) {
	src, srcEnvs, err := g.fetchSource()
	if err != nil {
		return cipkg.Derivation{}, cipkg.PackageMetadata{}, err
	}

	envs := []string{
		"buildFlags=",
		"installFlags=",
	}
	envs = append(envs, srcEnvs...)
	envs = append(envs, g.Env...)

	base := &utilities.BaseGenerator{
		Name:    g.Name,
		Builder: "{{.stdenv_python3}}/bin/python3",
		Args:    []string{"-I", "-B", "{{.setup}}/setup_default.py", "{{.stdenv}}"},
		Env:     envs,
		Dependencies: append([]utilities.BaseDependency{
			{Type: cipkg.DepsBuildHost, Generator: src},
			{Type: cipkg.DepsBuildHost, Generator: common.Stdenv},
			{Type: cipkg.DepsBuildHost, Generator: common.Git},
			{Type: cipkg.DepsBuildHost, Generator: common.Python3},
			{Type: cipkg.DepsBuildHost, Generator: common.PosixUtils},
			{Type: cipkg.DepsBuildHost, Generator: common.XCode},
			{Type: cipkg.DepsBuildHost, Generator: setup},
		}, g.Dependencies...),
	}
	return base.Generate(ctx)
}
