// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package stdenv

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"infra/libs/cipkg_new/base"
	"infra/libs/cipkg_new/base/generators"
	"infra/libs/cipkg_new/core"
)

func importWindows(cfg *Config, bins ...string) (gs []generators.Generator, err error) {
	// Import posix utilities from MinGW
	// We use bash.exe to locate where MinGW is installed.
	p, err := cfg.FindBinary("bash.exe")
	if err != nil {
		return nil, fmt.Errorf("failed to find MinGW: %w", err)
	}
	p = filepath.Dir(p)

	g := &generators.ImportTargets{
		Metadata: &core.Action_Metadata{Name: "posix_import"},
		Targets:  make(map[string]generators.ImportTarget),
	}
	for _, bin := range bins {
		bin = bin + ".exe"
		g.Targets[path.Join("bin", bin)] = generators.ImportTarget{
			Source: path.Join(p, bin),
		}
	}
	gs = append(gs, g)

	// Copy windows sdk
	winSDK := cfg.WinSDK
	if winSDK == nil {
		vsDir := os.Getenv("VSINSTALLDIR")
		if vsDir == "" {
			return nil, fmt.Errorf("failed to find visual studio: VSINSTALLDIR not set")
		}
		mf, err := os.Open(filepath.Join(vsDir, "win_sdk", "SDKManifest.xml"))
		if err != nil {
			return nil, fmt.Errorf("failed to open sdk manifest: %w", err)
		}
		defer mf.Close()
		ver, err := io.ReadAll(mf)
		if err != nil {
			return nil, fmt.Errorf("failed to read sdk manifest: %w", err)
		}

		winSDK = &generators.ImportTargets{
			Metadata: &core.Action_Metadata{Name: "winsdk_files"},
			Targets: map[string]generators.ImportTarget{
				"/": {Source: vsDir, Version: string(ver), Mode: fs.ModeDir},
			},
		}
	}
	gs = append(gs, winSDK)

	// Import platform-specific tools
	g, err = generators.FromPathBatch("windows_import", cfg.FindBinary,
		"attrib",
		"cmd",
		"where",
	)
	gs = append(gs, g)

	return
}

func (g *Generator) generateWindows(ctx *generators.Context, tmpl *base.Generator) error {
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
		return fmt.Errorf("host architecture not supported yet: %s", ctx.Platforms.Host)
	}

	tmpl.Env.Set("PROCESSOR_ARCHITECTURE", proc_arch)
	tmpl.Env.Set("winsdk_root", "{{.winsdk_files}}")
	tmpl.Env.Set("sdk_arch", sdk_arch)
	return nil
}
