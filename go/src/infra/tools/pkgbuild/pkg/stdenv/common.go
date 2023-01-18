// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stdenv

import (
	"bytes"
	"crypto"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builtins"
	"infra/libs/cipkg/utilities"

	"go.chromium.org/luci/cipd/client/cipd/ensure"
)

// TODO(fancl): Use all:setup after go 1.18.
//
//go:embed setup/*
var stdenv embed.FS

// Initialize resources defined in each platforms.
func init() {
	files, err := fs.Sub(setupFiles, path.Join("resources", runtime.GOOS))
	if err != nil {
		panic(err)
	}
	setup = &builtins.CopyFiles{
		Name: "setup",
		Files: builtins.FSWithMode{
			FS: files,
			ModeOverride: func(info fs.FileInfo) (fs.FileMode, error) {
				if path.Dir(info.Name()) == "bin" {
					return info.Mode() | fs.ModePerm, nil
				}
				return info.Mode(), nil
			},
		},
	}
}

var common struct {
	// Static files
	Stdenv cipkg.Generator

	// Prebuilt binaries
	Git     cipkg.Generator
	Python3 cipkg.Generator

	// Import or copy from host environment
	Imports []cipkg.Generator
}

var cipdPackages = []ensure.PackageDef{}

const (
	cipdVersionGit     = "version:2@2.36.1.chromium.8"
	cipdVersionCPython = "version:2@3.8.10.chromium.24"
)

// Generate list of dependencies including all common components
func dependencies(stdenv []cipkg.Generator, extra []utilities.BaseDependency) (deps []utilities.BaseDependency) {
	for _, g := range stdenv {
		deps = append(deps, utilities.BaseDependency{
			Type:      cipkg.DepsBuildHost,
			Generator: g,
		})
	}
	deps = append(deps, extra...)

	deps = append(deps,
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Stdenv},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Git},
		utilities.BaseDependency{Type: cipkg.DepsBuildHost, Generator: common.Python3},
	)
	for _, g := range common.Imports {
		deps = append(deps, utilities.BaseDependency{
			Type:      cipkg.DepsBuildHost,
			Generator: g,
		})
	}
	return
}

// Initialize the stdenv. If finder is nil, binaries will be imported from
// PATH.
func Init(os string, finder builtins.FindBinaryFunc) (err error) {
	if finder == nil {
		finder = exec.LookPath
	}

	common.Git = &builtins.CIPDEnsure{
		Name: "stdenv_git",
		Ensure: ensure.File{
			PackagesBySubdir: map[string]ensure.PackageSlice{
				"": {
					{PackageTemplate: "infra/3pp/tools/git/${platform}", UnresolvedVersion: cipdVersionGit},
				},
			},
		},
	}
	common.Python3 = &builtins.CIPDEnsure{
		Name: "stdenv_python3",
		Ensure: ensure.File{
			PackagesBySubdir: map[string]ensure.PackageSlice{
				"": {
					{PackageTemplate: "infra/3pp/tools/cpython3/${platform}", UnresolvedVersion: cipdVersionCPython},
				},
			},
		},
	}

	common.Stdenv = &builtins.CopyFiles{
		Name:  "stdenv",
		Files: stdenv,
	}

	posixUtils := []string{
		"awk",
		"basename",
		"bash",
		"cat",
		"cut",
		"chmod",
		"cmp",
		"cp",
		"date",
		"dirname",
		"echo",
		"env",
		"expr",
		"false",
		"file",
		"find",
		"grep",
		"gzip",
		"head",
		"hostname",
		"id",
		"install",
		"ls",
		"mkdir",
		"mktemp",
		"mv",
		"ln",
		"od",
		"patch",
		"perl",
		"ps",
		"rm",
		"rmdir",
		"sh",
		"sleep",
		"sort",
		"tail",
		"tar",
		"touch",
		"tr",
		"true",
		"uniq",
		"wc",
		"which",
		"uname",
	}

	// OS specified
	switch os {
	case "linux":
		posixUtils = append(posixUtils, "cpio", "egrep", "fgrep")
		if common.Imports, err = importLinux(finder, posixUtils...); err != nil {
			return
		}
	case "darwin":
		posixUtils = append(posixUtils, "cpio", "egrep", "fgrep")
		if common.Imports, err = importDarwin(finder, posixUtils...); err != nil {
			return
		}
	case "windows":
		posixUtils = append(posixUtils, "cygpath", "nproc")
		if common.Imports, err = importWindows(finder, posixUtils...); err != nil {
			return
		}
	}

	return
}

func importLinux(finder builtins.FindBinaryFunc, bins ...string) (gs []cipkg.Generator, err error) {
	// Import posix utilities
	g, err := builtins.FromPathBatch("posix_import", finder, bins...)
	if err != nil {
		return nil, err
	}
	gs = append(gs, g)

	// Import docker
	g, err = builtins.FromPathBatch("docker_import", finder, "docker")
	if err != nil {
		return nil, err
	}
	gs = append(gs, g)

	return
}

func importDarwin(finder builtins.FindBinaryFunc, bins ...string) (gs []cipkg.Generator, err error) {
	// Import posix utilities
	g, err := builtins.FromPathBatch("posix_import", finder, bins...)
	if err != nil {
		return nil, err
	}
	gs = append(gs, g)

	// Import xcode directory
	cmd := exec.Command("xcode-select", "--print-path")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	path := string(bytes.TrimSpace(out))

	cmd = exec.Command(filepath.Join(path, "usr", "bin", "xcodebuild"), "-version")
	out, err = cmd.Output()
	if err != nil {
		return nil, err
	}
	ver := string(bytes.TrimSpace(out))

	gs = append(gs, &builtins.Import{
		Name: "xcode_import",
		Targets: []builtins.ImportTarget{
			{Source: path, Destination: "Developer", Version: ver, Type: builtins.ImportDirectory},
		},
	})

	// Import platform-specific tools
	gs = append(gs, &builtins.Import{
		Name: "darwin_import",
		Targets: []builtins.ImportTarget{
			{Source: "/usr/bin/codesign", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/sw_vers", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/xcode-select", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/xcrun", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/hdiutil", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/pkgbuild", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/productbuild", Destination: "bin", Type: builtins.ImportExecutable},

			// Using compilers without wrappers require configuring Apple Framework properly, which isn't trivial.
			// See also: https://github.com/NixOS/nixpkgs/tree/master/pkgs/os-specific/darwin/apple-sdk
			{Source: "/usr/bin/cc", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/c++", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/clang", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/clang++", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/gcc", Destination: "bin", Type: builtins.ImportExecutable},
			{Source: "/usr/bin/g++", Destination: "bin", Type: builtins.ImportExecutable},
		},
	})

	return
}

func importWindows(finder builtins.FindBinaryFunc, bins ...string) (gs []cipkg.Generator, err error) {
	// Import posix utilities from MinGW
	// We use bash.exe to locate where MinGW is installed.
	path, err := finder("bash.exe")
	if err != nil {
		return nil, fmt.Errorf("failed to find MinGW: %w", err)
	}
	path = filepath.Dir(path)

	g := &builtins.Import{Name: "posixUtils_import"}
	for _, bin := range bins {
		g.Targets = append(g.Targets, builtins.ImportTarget{
			Source:      filepath.Join(path, bin+".exe"),
			Destination: "bin",
			Type:        builtins.ImportExecutable,
		})
	}
	gs = append(gs, g)

	// Copy windows sdk
	vsDir := os.Getenv("VSINSTALLDIR")
	if vsDir == "" {
		return nil, fmt.Errorf("failed to find visual studio: VSINSTALLDIR not set")
	}
	vsFs := os.DirFS(vsDir)
	mf, err := vsFs.Open("win_sdk/SDKManifest.xml")
	if err != nil {
		return nil, fmt.Errorf("failed to open sdk manifest: %w", err)
	}
	defer mf.Close()
	ver, err := io.ReadAll(mf)
	if err != nil {
		return nil, fmt.Errorf("failed to read sdk manifest: %w", err)
	}
	gs = append(gs, &builtins.CopyFiles{
		Name:    "winsdk_files",
		Files:   vsFs,
		Version: string(ver),
	})

	// Import platform-specific tools
	g, err = builtins.FromPathBatch("windows_import", finder,
		"attrib",
		"cmd",
		"where",
	)
	gs = append(gs, g)

	return
}

type Generator struct {
	Name         string
	Source       Source
	Env          []string
	Dependencies []utilities.BaseDependency

	CacheKey string
	Version  string
}

//go:embed git_archive.py
var gitSource embed.FS

func (g *Generator) fetchSource() (cipkg.Generator, string, error) {
	// The name of the source derivation. It's also used in environment variable
	// srcs to pointing to the location of source file(s), which will be expanded
	// to absolute path by utilities.BaseGenerator.
	name := fmt.Sprintf("%s_source", g.Name)
	srcPath := fmt.Sprintf("{{.%s}}", name)
	switch s := g.Source.(type) {
	case *SourceGit:
		return &utilities.BaseGenerator{
			Name:    name,
			Builder: filepath.Join("{{.stdenv_python3}}", "bin", "python3"),
			Args:    []string{"-I", "-B", filepath.Join("{{.git_source}}", "git_archive.py"), s.URL, s.Ref},
			Env:     []string{"PATH=" + filepath.Join("{{.stdenv_git}}", "bin")},
			Dependencies: append([]utilities.BaseDependency{
				{Type: cipkg.DepsBuildHost, Generator: common.Git},
				{Type: cipkg.DepsBuildHost, Generator: common.Python3},
				{Type: cipkg.DepsBuildHost, Generator: &builtins.CopyFiles{
					Name:  "git_source",
					Files: gitSource,
				}},
			}),
			Version:  s.Version,
			CacheKey: s.CacheKey,
		}, "srcs=" + filepath.Join(srcPath, "src.tar"), nil
	case *SourceURLs:
		urls := builtins.FetchURLs{
			Name: name,
		}
		var srcs []string
		for _, u := range s.URLs {
			urls.URLs = append(urls.URLs, builtins.FetchURL{
				Name:          name,
				URL:           u.URL,
				Filename:      u.Filename,
				HashAlgorithm: u.HashAlgorithm,
				HashString:    u.HashString,
			})
			srcs = append(srcs, filepath.Join(srcPath, u.Filename))
		}
		return &utilities.WithMetadata{
			Generator: &urls,
			Metadata: cipkg.PackageMetadata{
				Version:  s.Version,
				CacheKey: s.CacheKey,
			},
		}, fmt.Sprintf("srcs=%s", strings.Join(srcs, string(filepath.ListSeparator))), nil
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
