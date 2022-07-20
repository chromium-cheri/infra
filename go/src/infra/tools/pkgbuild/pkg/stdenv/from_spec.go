// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stdenv

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"
	"infra/tools/pkgbuild/pkg/spec"

	"google.golang.org/protobuf/proto"
)

// TODO: Use all:from_spec/build-support after go 1.18
//go:embed from_spec/*
var fromSpecSupport embed.FS

type SpecStorgage struct {
	Directory string
	Platform  string

	pkgs map[string]*Generator
}

func (ss *SpecStorgage) LoadPackageDef(pkg string) (*spec.PackageDef, error) {
	return spec.LoadPackageDef(ss.Directory, pkg)
}

func (ss *SpecStorgage) FromSpec(pkg string) (cipkg.Generator, error) {
	def, err := ss.LoadPackageDef(pkg)
	if err != nil {
		return nil, err
	}

	// Copy files for building from spec
	defDrv := &builtins.CopyFiles{
		Name:  fmt.Sprintf("%s_from_spec_def", def.Name),
		Files: def.Dir,
	}
	fromSpecFS, err := fs.Sub(fromSpecSupport, "from_spec")
	if err != nil {
		return nil, err
	}
	fromSpecDrv := &builtins.CopyFiles{
		Name:  "from_spec_support",
		Files: fromSpecFS,
	}

	// Construst Create from Spec
	create := &spec.Spec_Create{}

	for _, c := range def.Spec.GetCreate() {
		if c.GetPlatformRe() != "" {
			matched, err := regexp.MatchString(c.GetPlatformRe(), ss.Platform)
			if err != nil {
				return nil, err
			}
			if !matched {
				continue
			}
		}

		proto.Merge(create, c)
	}

	// Fetch source
	var src Source
	switch source := create.GetSource(); source.GetMethod().(type) {
	case *spec.Spec_Create_Source_Git:
		// source.GetGit()
	case *spec.Spec_Create_Source_Url:
		u := source.GetUrl()
		ext := u.GetExtension()
		if ext == "" {
			ext = ".tar.gz"
		}
		src = &SourceURL{
			URL:           u.GetDownloadUrl(),
			Filename:      fmt.Sprintf("%s-%s%s", def.Name, u.GetVersion(), ext),
			HashAlgorithm: builtins.HashIgnore,
		}
	case *spec.Spec_Create_Source_Cipd:
		// source.GetCipd()
	case *spec.Spec_Create_Source_Script:
		// source.GetScript()
	}

	// Get build commands
	build := create.GetBuild()
	installArgs := build.GetInstall()
	if len(installArgs) == 0 {
		installArgs = []string{"install.sh"}
	}
	installArgs[0] = filepath.Join(fmt.Sprintf("{{.%s}}", defDrv.Name), installArgs[0])
	fromSpecInstall, err := json.Marshal(installArgs)
	if err != nil {
		return nil, err
	}

	// Generate dependencies
	deps := []utilities.BaseDependency{
		{Type: cipkg.DepsBuildHost, Generator: defDrv},
		{Type: cipkg.DepsBuildHost, Generator: fromSpecDrv},
	}
	for _, dep := range build.GetTool() {
		g, err := ss.FromSpec(dep)
		if err != nil {
			return nil, err
		}
		deps = append(deps, utilities.BaseDependency{
			Type:      cipkg.DepsBuildHost,
			Generator: g,
		})
	}
	for _, dep := range build.GetDep() {
		g, err := ss.FromSpec(dep)
		if err != nil {
			return nil, err
		}
		deps = append(deps, utilities.BaseDependency{
			Type:      cipkg.DepsHostTarget,
			Generator: g,
		})
	}

	return &SpecGenerator{
		base: &Generator{
			Name:         def.Name,
			Source:       src,
			Dependencies: deps,
			Env: []string{
				fmt.Sprintf("fromSpecInstall=%s", fromSpecInstall),
			},
		},
	}, nil
}

type SpecGenerator struct {
	base *Generator
}

func (g *SpecGenerator) Generate(ctx *cipkg.BuildContext) (cipkg.Derivation, cipkg.PackageMetadata, error) {
	drv, meta, err := g.base.Generate(ctx)
	if err != nil {
		return cipkg.Derivation{}, cipkg.PackageMetadata{}, err
	}
	drv.Env = append(drv.Env,
		"_3PP_PLATFORM=linux-amd64",
		"CROSS_TRIPLE=x86_64-pc-linux-gnu",
	)
	return drv, meta, nil
}
