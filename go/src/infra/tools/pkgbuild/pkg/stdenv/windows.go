// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stdenv

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"

	"infra/libs/cipkg"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/builtins"
)

func importWindows(cfg *Config, bins ...string) (gs []builds.Generator, err error) {
	// Import posix utilities from MinGW
	// We use bash.exe to locate where MinGW is installed.
	bpath, err := cfg.FindBinary("bash.exe")
	if err != nil {
		return nil, fmt.Errorf("failed to find MinGW: %w", err)
	}
	bpath = filepath.Dir(bpath)

	g := cipkg.ImportTargets{
		Metadata:  cipkg.PackageMetadata{Name: "posix_import"},
		Generator: builtins.ImportTargets{},
	}
	for _, bin := range bins {
		g.Generator[path.Join("bin", bin+".exe")] = builtins.ImportTarget{
			Source: filepath.Join(bpath, bin+".exe"),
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

		winSDK = &cipkg.CopyFiles{
			Metadata: cipkg.PackageMetadata{Name: "winsdk_files"},
			Generator: builtins.CopyFiles{
				Files:   vsFs,
				Version: string(ver),
			},
		}
	}
	gs = append(gs, winSDK)

	// Import platform-specific tools
	g, err = cipkg.FromPathBatch("windows_import", cfg.FindBinary,
		"attrib",
		"cmd",
		"where",
	)
	gs = append(gs, g)

	return
}

func (g *Generator) generateWindows(ctx *builds.BuildContext, tmpl *cipkg.BaseGenerator) error {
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
