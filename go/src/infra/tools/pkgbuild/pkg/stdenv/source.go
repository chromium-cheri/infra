// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stdenv

import (
	"crypto"
	"embed"
	"fmt"
	"infra/libs/cipkg"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/builtins"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/system/environ"
)

//go:embed git_archive.py
var gitSource embed.FS

func (g *Generator) fetchSource() (builds.Generator, string, error) {
	// The name of the source derivation. It's also used in environment variable
	// srcs to pointing to the location of source file(s), which will be expanded
	// to absolute path by utilities.BaseGenerator.
	name := fmt.Sprintf("%s_source", g.Name)
	srcPath := fmt.Sprintf("{{.%s}}", name)
	switch s := g.Source.(type) {
	case *SourceGit:
		return &cipkg.BaseGenerator{
			Metadata: cipkg.PackageMetadata{
				Name:     name,
				Version:  s.Version,
				CacheKey: s.CacheKey,
			},
			Args: []string{
				filepath.Join("{{.stdenv_python3}}", "bin", "python3"),
				"-I", "-B", filepath.Join("{{.git_source}}", "git_archive.py"), s.URL, s.Ref,
			},
			Env: environ.New([]string{
				"PATH=" + filepath.Join("{{.stdenv_git}}", "bin"),
			}),
			Dependencies: append([]cipkg.BaseDependency{
				{Type: builds.DepsBuildHost, Generator: git},
				{Type: builds.DepsBuildHost, Generator: cpython},
				{Type: builds.DepsBuildHost, Generator: &cipkg.CopyFiles{
					Metadata:  cipkg.PackageMetadata{Name: "git_source"},
					Generator: builtins.CopyFiles{Files: gitSource},
				}},
			}),
		}, "srcs=" + filepath.Join(srcPath, "src.tar"), nil
	case *SourceURLs:
		urls := cipkg.FetchURLs{
			Metadata: cipkg.PackageMetadata{
				Name:     name,
				Version:  s.Version,
				CacheKey: s.CacheKey,
			},
			Generator: builtins.FetchURLs{},
		}
		var srcs []string
		for _, u := range s.URLs {
			urls.Generator[u.Filename] = builtins.FetchURL{
				URL:           u.URL,
				HashAlgorithm: u.HashAlgorithm,
				HashString:    u.HashString,
			}
			srcs = append(srcs, filepath.Join(srcPath, u.Filename))
		}
		return &urls, fmt.Sprintf("srcs=%s", strings.Join(srcs, string(filepath.ListSeparator))), nil
	default:
		return nil, "", fmt.Errorf("unknown source type %#v:", s)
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
	HashString    string
}

type SourceURLs struct {
	URLs []SourceURL

	CacheKey string
	Version  string
}

func (s *SourceURLs) isSourceMethod() {}
