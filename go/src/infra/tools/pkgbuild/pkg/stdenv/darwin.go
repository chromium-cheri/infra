// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stdenv

import (
	"bytes"
	"os/exec"
	"path"
	"path/filepath"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/builtins"
)

func importDarwin(cfg *Config, bins ...string) (gs []builds.Generator, err error) {
	// Import posix utilities
	g, err := cipkg.FromPathBatch("posix_import", cfg.FindBinary, bins...)
	if err != nil {
		return nil, err
	}
	gs = append(gs, g)

	// Import xcode directory
	xcode := cfg.XcodeDeveloper
	if xcode == nil {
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

		xcode = &cipkg.ImportTargets{
			Metadata: cipkg.PackageMetadata{Name: "xcode_import"},
			Generator: builtins.ImportTargets{
				"Developer": {Source: path, Version: ver},
			},
		}
	}
	gs = append(gs, xcode)

	// Import platform-specific tools
	imports := &cipkg.ImportTargets{
		Metadata:  cipkg.PackageMetadata{Name: "darwin_import"},
		Generator: builtins.ImportTargets{},
	}
	for _, t := range []builtins.ImportTarget{
		{Source: "/usr/bin/codesign"},
		{Source: "/usr/bin/sw_vers"},
		{Source: "/usr/bin/xcode-select"},
		{Source: "/usr/bin/xcrun"},
		{Source: "/usr/bin/hdiutil"},
		{Source: "/usr/bin/pkgbuild"},
		{Source: "/usr/bin/productbuild"},

		// Using compilers without wrappers require configuring Apple Framework properly, which isn't trivial.
		// See also: https://github.com/NixOS/nixpkgs/tree/master/pkgs/os-specific/darwin/apple-sdk
		{Source: "/usr/bin/cc"},
		{Source: "/usr/bin/c++"},
		{Source: "/usr/bin/clang"},
		{Source: "/usr/bin/clang++"},
		{Source: "/usr/bin/gcc"},
		{Source: "/usr/bin/g++"},
	} {
		imports.Generator[path.Join("bin", filepath.Base(t.Source))] = t
	}
	gs = append(gs, imports)

	return
}

func (g *Generator) generateDarwin(ctx *builds.BuildContext, tmpl *cipkg.BaseGenerator) error {
	tmpl.Env.Set("osx_developer_root", "{{.darwin_import}}/Developer")

	// Env GREP added here to skip the configure testing them.
	// TODO(fancl): Update the specs to include gnu grep in the tools if
	// configure.ac expects gnu tools.
	tmpl.Env.Set("GREP", "{{.posix_import}}/bin/grep")
	return nil
}
