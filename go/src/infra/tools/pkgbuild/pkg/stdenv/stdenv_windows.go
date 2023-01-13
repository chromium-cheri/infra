// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stdenv

import (
	"embed"
	"fmt"
	"path/filepath"

	"infra/libs/cipkg"
	"infra/libs/cipkg/utilities"
)

var (
	//go:embed resources/windows
	setupFiles embed.FS
	setup      cipkg.Generator
)

func (g *Generator) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, cipkg.PackageMetadata, error) {
	src, srcsEnv, err := g.fetchSource()
	if err != nil {
		return cipkg.Derivation{}, cipkg.PackageMetadata{}, err
	}

	var deps []utilities.BaseDependency
	deps = append(deps, g.Dependencies...)
	deps = append(deps,
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: src},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: setup},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Stdenv},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Git},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Python3},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.PosixUtils},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Winsdk},
	)

	proc_arch := ctx.Platforms.Build.Arch()
	if proc_arch == "386" {
		proc_arch = "x86"
	}

	sdk_arch := map[string]string{
		"386":   "x86",
		"amd64": "x64",
		"arm64": "arm64",
	}[ctx.Platforms.Host.Arch()]
	if sdk_arch == "" {
		return cipkg.Derivation{}, cipkg.PackageMetadata{}, fmt.Errorf("host architecture not supported yet: %s", ctx.Platforms.Host)
	}

	base := &utilities.BaseGenerator{
		Name:    g.Name,
		Builder: filepath.Join("{{.stdenv_python3}}", "bin", "python3"),
		Args:    []string{"-I", "-B", filepath.Join("{{.stdenv}}", "setup", "main.py")},
		Env: append([]string{
			fmt.Sprintf("PROCESSOR_ARCHITECTURE=%s", proc_arch),
			"winsdk_root={{.winsdk_files}}",
			fmt.Sprintf("sdk_arch=%s", sdk_arch),
			"buildFlags=",
			"installFlags=",
			srcsEnv,
		}, g.Env...),
		Dependencies: deps,
		CacheKey:     g.CacheKey,
		Version:      g.Version,
	}
	return base.Generate(ctx)
}
