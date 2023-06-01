// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stdenv

import (
	"crypto"
	"embed"
	"fmt"
	"path/filepath"
	"strings"

	"infra/libs/cipkg_new/base"
	"infra/libs/cipkg_new/base/generators"
	"infra/libs/cipkg_new/core"

	"go.chromium.org/luci/common/system/environ"
)

var (
	//go:embed git_archive.py
	gitSourceEmbed embed.FS
	gitSource      = generators.InitEmbeddedFS(
		&core.Action_Metadata{Name: "git_source"},
		gitSourceEmbed,
	)
)

func (g *Generator) fetchSource() (ret generators.Generator, srcsEnv environ.Env, err error) {
	srcsEnv = environ.New(nil)

	// The name of the source derivation. It's also used in environment variable
	// srcs to pointing to the location of source file(s), which will be expanded
	// to absolute path by utilities.BaseGenerator.
	name := fmt.Sprintf("%s_source", g.Name)
	srcPath := fmt.Sprintf("{{.%s}}", name)
	switch s := g.Source.(type) {
	case *SourceGit:
		env := environ.New(nil)
		env.Set("PATH", filepath.Join("{{.stdenv_git}}", "bin"))
		ret = &base.Generator{
			Metadata: &core.Action_Metadata{
				Name:     name,
				Version:  s.Version,
				CacheKey: s.CacheKey,
			},
			Args: []string{
				filepath.Join("{{.stdenv_python3}}", "bin", "python3"),
				"-I", "-B",
				filepath.Join("{{.git_source}}", "git_archive.py"), s.URL, s.Ref,
			},
			Env: env,
			Dependencies: append([]generators.Dependency{
				{Type: generators.DepsBuildHost, Generator: git},
				{Type: generators.DepsBuildHost, Generator: cpython},
				{Type: generators.DepsBuildHost, Generator: gitSource},
			}),
		}
		srcsEnv.Set("srcs", filepath.Join(srcPath, "src.tar"))
		return
	case *SourceURLs:
		urls := generators.FetchURLs{
			Metadata: &core.Action_Metadata{
				Name:     name,
				Version:  s.Version,
				CacheKey: s.CacheKey,
			},
			URLs: make(map[string]generators.FetchURL),
		}
		var srcs []string
		for _, u := range s.URLs {
			urls.URLs[u.Filename] = generators.FetchURL{
				URL:           u.URL,
				HashAlgorithm: u.HashAlgorithm,
				HashValue:     u.HashValue,
			}
			srcs = append(srcs, filepath.Join(srcPath, u.Filename))
		}

		ret = &urls
		srcsEnv.Set("srcs", strings.Join(srcs, string(filepath.ListSeparator)))
		return
	default:
		err = fmt.Errorf("unknown source type %#v:", s)
		return
	}
}

type Source interface {
	isSourceMethod()
}

type SourceGit struct {
	// The url to the git repository. Support any protocol used by the git
	// command line interfaces.
	URL string

	// The reference for the git repo. Can be anything supported by git checkout.
	// Typical use cases:
	// - refs/tags/xxx
	// - 8e8722e14772727b0e1cd5bd925a0f089611a60b
	Ref string

	CacheKey string
	Version  string
}

func (s *SourceGit) isSourceMethod() {}

type SourceURL struct {
	URL           string
	Filename      string
	HashAlgorithm crypto.Hash
	HashValue     string
}

type SourceURLs struct {
	URLs []SourceURL

	CacheKey string
	Version  string
}

func (s *SourceURLs) isSourceMethod() {}
