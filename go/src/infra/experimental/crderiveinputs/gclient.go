// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/exec"

	"infra/experimental/crderiveinputs/inputpb"
	"infra/experimental/crderiveinputs/inputs"
)

//go:embed all:embed
var embedded embed.FS

type EmbedTools string

func ExtractEmbed(args *Args) (EmbedTools, error) {
	if err := os.RemoveAll(filepath.Join(args.CacheDirectory, "embed")); err != nil {
		return "", nil
	}

	// NOTE - this is dumb, but I didn't find a routine to recursively one FS to
	// a location on disk...
	err := fs.WalkDir(embedded, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(args.CacheDirectory, path)
		if d.IsDir() {
			err := os.Mkdir(target, 0700)
			if os.IsExist(err) {
				return nil
			}
			return err
		}

		infile, err := embedded.Open(path)
		if err != nil {
			return err
		}
		outfile, err := os.Create(target)
		if err != nil {
			return err
		}
		defer func() {
			if err := outfile.Close(); err != nil {
				panic(err)
			}
		}()
		_, err = io.Copy(outfile, infile)
		return err
	})
	if err != nil {
		return "", err
	}
	return EmbedTools(filepath.Join(args.CacheDirectory, "embed")), nil
}

type GclientGitDep struct {
	Repo string `json:"repo"`
	Rev  string `json:"rev"`
}

type GclientCipdPackage struct {
	Package string `json:"package"`
	Version string `json:"version"`
}

type GclientCipdDep struct {
	Packages []GclientCipdPackage
}

type GclientDEPS struct {
	StrVars     map[string]string         `json:"str_vars"`
	BoolVars    map[string]bool           `json:"bool_vars"`
	GitDeps     map[string]GclientGitDep  `json:"git_deps"`
	CipdDeps    map[string]GclientCipdDep `json:"cipd_deps"`
	RecurseDeps []string                  `json:"recursedeps"`
}

func (e EmbedTools) ParseDEPS(ctx context.Context, DEPSContent string, oracle *Oracle, manifest *inputpb.Manifest) error {
	TODO("give path prefix to ParseDEPS")
	TODO("respect use_relative_deps")

	TODO("improve gclient_deps_parser to have a real CLI and accept vars")
	TODO("reduce the amount of gclient embedding")
	TODO("hard-coding target_os=linux target_cpu=x64")
	cmd := exec.Command(ctx, "vpython3", filepath.Join(string(e), "scripts", "gclient_deps_parser.py"), "linux", "x64")
	cmd.Stdin = strings.NewReader(DEPSContent)
	cmd.Stderr = os.Stderr
	outJSON, err := cmd.Output()
	if err != nil {
		return err
	}

	ret := &GclientDEPS{}
	if err := json.Unmarshal(outJSON, ret); err != nil {
		return err
	}

	for subdir, gitdep := range ret.GitDeps {
		_, err := oracle.GitRepo(gitdep.Repo).Pin(inputs.Sources(manifest, subdir), gitdep.Rev)
		if err != nil {
			return err
		}
	}

	for subdir, cipddeps := range ret.CipdDeps {
		for _, pkg := range cipddeps.Packages {
			if err := oracle.ResolveCIPD(inputs.Sources(manifest, subdir), pkg.Package, pkg.Version); err != nil {
				return err
			}
		}
	}

	TODO("resolve recursedeps")

	return nil
}
