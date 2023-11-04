// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/exec"
	"go.chromium.org/luci/common/flag/stringmapflag"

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

type GclientHook struct {
	Name      string   `json:"name"`
	Pattern   string   `json:"pattern"`
	Action    []string `json:"action"`
	Condition string   `json:"condition"`
}

type GclientDEPS struct {
	UseRelativeDeps bool                      `json:"use_relative_deps"`
	GitDeps         map[string]GclientGitDep  `json:"git_deps"`
	CipdDeps        map[string]GclientCipdDep `json:"cipd_deps"`
	Vars            GClientVars               `json:"vars"`
	RecurseDeps     []string                  `json:"recursedeps"`
	Hooks           []GclientHook             `json:"hooks"`
}

type GClientVars struct {
	HostOS    string              `json:"host_os"`
	HostCPU   string              `json:"host_cpu"`
	TargetOS  string              `json:"target_os"`
	TargetCPU string              `json:"target_cpu"`
	StrVars   stringmapflag.Value `json:"str_vars"`
	BoolVars  boolmapflag         `json:"bool_vars"`
}

func (v *GClientVars) AddToFlagset(fs *flag.FlagSet) {
	fs.StringVar(&v.HostOS, "gclient-host-os", "linux",
		"Use to set gclient host_os argument (e.g. linux).")

	fs.StringVar(&v.HostCPU, "gclient-host-cpu", "x64",
		"Use to set gclient host_os argument (e.g. x64).")

	fs.StringVar(&v.TargetOS, "gclient-target-os", "linux",
		"Use to set gclient target_os argument (e.g. linux).")

	fs.StringVar(&v.TargetCPU, "gclient-target-cpu", "x64",
		"Use to set gclient target_cpu argument (e.g. x64).")

	fs.Var(&v.StrVars, "gclient-str",
		"Use to set gclient string argument (e.g. varname=value).")

	fs.Var(&v.BoolVars, "gclient-bool",
		"Use to set gclient bool arguments (e.g. varname=true, varname=false, varname (implies true)).")
}

func (v GClientVars) MakeArgs() []string {
	ret := make([]string, 0, 4+len(v.StrVars)+len(v.BoolVars))
	ret = append(ret, "--target-os", v.TargetOS)
	ret = append(ret, "--target-cpu", v.TargetCPU)
	ret = append(ret, "--host-os", v.HostOS)
	ret = append(ret, "--host-cpu", v.HostCPU)
	for varname, value := range v.StrVars {
		ret = append(ret, "--str-var", fmt.Sprintf("%s=%s", varname, value))
	}
	for varname, value := range v.BoolVars {
		ret = append(ret, "--bool-var", fmt.Sprintf("%s=%t", varname, value))
	}
	return ret
}

func (e EmbedTools) ParseDEPS(ctx context.Context, oracle *Oracle, manifest *inputpb.Manifest, sourcepath string, vars GClientVars) error {
	depsPath := path.Join(sourcepath, "DEPS")
	Logger.Infof("Processing %s", depsPath)

	DEPSContent, err := oracle.GitPinFromSource(manifest.Sources[sourcepath]).CatBlob("DEPS")
	if err != nil {
		return err
	}

	cmd := exec.Command(ctx, "vpython3", append([]string{
		filepath.Join(string(e), "scripts", "gclient_deps_parser.py"),
		"--DEPS-filename", depsPath,
	}, vars.MakeArgs()...)...)
	cmd.Stdin = strings.NewReader(DEPSContent)
	cmd.Stderr = os.Stderr
	outJSON, err := cmd.Output()
	if err != nil {
		return err
	}

	parsed := &GclientDEPS{}
	if err := json.Unmarshal(outJSON, parsed); err != nil {
		return err
	}

	for subdir, gitdep := range parsed.GitDeps {
		target := subdir
		if parsed.UseRelativeDeps {
			target = path.Join(sourcepath, subdir)
		}
		_, err := oracle.GitRepo(gitdep.Repo).Pin(inputs.Sources(manifest, target), gitdep.Rev)
		if err != nil {
			return err
		}
	}

	for subdir, cipddeps := range parsed.CipdDeps {
		target := subdir
		if parsed.UseRelativeDeps {
			target = path.Join(sourcepath, subdir)
		}
		for _, pkg := range cipddeps.Packages {
			if err := oracle.ResolveCIPD(inputs.Sources(manifest, target), pkg.Package, pkg.Version); err != nil {
				return err
			}
		}
	}

	for _, hook := range parsed.Hooks {
		TODO("resolve %q hook", hook.Name)
	}

	TODO("write gn args file")

	for _, subdir := range parsed.RecurseDeps {
		target := subdir
		if parsed.UseRelativeDeps {
			target = path.Join(sourcepath, subdir)
		}

		if manifest.Sources[target] != nil {
			if err := e.ParseDEPS(ctx, oracle, manifest, target, parsed.Vars); err != nil {
				return err
			}
		}
	}

	return nil
}
