// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"bytes"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"

	"infra/libs/cipkg/actions"
	"infra/libs/cipkg/builds"
	"infra/libs/cipkg/fsutils"

	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/cipd/client/cipd/template"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/system/environ"
)

// CIPDExport is used for downloading CIPD packages. It behaves similar to
// `cipd export` for the provided ensure file and use ${out} as the cipd
// root path.
type CIPDExport struct {
	Ensure   ensure.File
	Expander template.Expander

	ConfigFile          string
	CacheDir            string
	HTTPUserAgentPrefix string
	MaxThreads          int
	ParallelDownloads   int
	AdmissionPlugin     string
	ServiceURL          string
}

func (c CIPDExport) Generate(ctx *builds.BuildContext) (actions.Action, error) {
	// Expand template based on ctx.Platform.Host before pass it to cipd client
	// for cross-compile
	expander := c.Expander
	if expander == nil {
		expander = template.Platform{
			OS:   cipdOS(ctx.Platforms.Host.OS()),
			Arch: cipdArch(ctx.Platforms.Host.Arch()),
		}.Expander()
	}

	ef, err := expandEnsureFile(&c.Ensure, expander)
	if err != nil {
		return nil, fmt.Errorf("failed to expand ensure file: %v: %w", c.Ensure, err)
	}

	var w strings.Builder
	if err := ef.Serialize(&w); err != nil {
		return nil, fmt.Errorf("failed to encode ensure file: %v: %w", ef, err)
	}

	// Generate the package for ensure file which cipd export depends on.
	const efName = "ensure_file.txt"
	memFS := fsutils.NewMemFS()
	if err := memFS.Add(fsutils.FileData{
		Name: efName,
		Size: int64(w.Len()),
		Mode: fs.ModePerm,
	}.ToFSFile(strings.NewReader(w.String()))); err != nil {
		return nil, err
	}
	cf, err := CopyFiles{Files: memFS}.Generate(ctx)
	if err != nil {
		return nil, err
	}
	cfPkg := ctx.Packages.Add(cf)
	efPath := filepath.Join(cfPkg.Directory(), efName)

	// Pass all host environment variables to cipd unless overridden.
	envs := environ.FromCtx(ctx)
	addEnv := func(k string, v any) {
		if vv := reflect.ValueOf(v); !vv.IsValid() || vv.IsZero() {
			return
		}
		envs.Set(k, fmt.Sprintf("%v", v))
	}

	addEnv(cipd.EnvConfigFile, c.ConfigFile)
	addEnv(cipd.EnvCacheDir, c.CacheDir)
	addEnv(cipd.EnvHTTPUserAgentPrefix, c.HTTPUserAgentPrefix)
	addEnv(cipd.EnvMaxThreads, c.MaxThreads)
	addEnv(cipd.EnvParallelDownloads, c.ParallelDownloads)
	addEnv(cipd.EnvAdmissionPlugin, c.AdmissionPlugin)
	addEnv(cipd.EnvCIPDServiceURL, c.ServiceURL)

	cmd := CIPDCommand("export", "--root", "${out}", "--ensure-file", efPath)
	return &actions.Command{
		Args:        cmd.Args,
		Env:         envs,
		ExpandArgs:  true,
		Platform:    ctx.Platforms.Build,
		FixedOutput: fmt.Sprintf("cipd:%s", cfPkg.ID()),
		Inputs:      []string{cfPkg.ID()},
	}, nil
}

func cloneEnsureFile(ef *ensure.File) (*ensure.File, error) {
	var s bytes.Buffer
	if err := ef.Serialize(&s); err != nil {
		return nil, err
	}
	return ensure.ParseFile(&s)
}

func expandEnsureFile(ef *ensure.File, expander template.Expander) (*ensure.File, error) {
	ef, err := cloneEnsureFile(ef)
	if err != nil {
		return nil, err
	}

	for dir, slice := range ef.PackagesBySubdir {
		var s ensure.PackageSlice
		for _, p := range slice {
			pkg, err := p.Expand(expander)
			switch err {
			case template.ErrSkipTemplate:
				continue
			case nil:
			default:
				return nil, errors.Annotate(err, "expanding %#v", pkg).Err()
			}
			p.PackageTemplate = pkg
			s = append(s, p)
		}
		ef.PackagesBySubdir[dir] = s
	}
	return ef, nil
}

func cipdOS(os string) string {
	if os == "darwin" {
		return "mac"
	}
	return os
}

func cipdArch(arch string) string {
	if arch == "arm" {
		return "armv6l"
	}
	return arch
}

// Create a exec.Cmd for cipd which lookup and expands 'cipd' to it's path.
// exec.Command already did that and store the path in Cmd.Path, but doesn't
// work properly for .bat script.
func CIPDCommand(arg ...string) *exec.Cmd {
	cipd := lookup("cipd")

	// Use cmd to execute batch file on windows.
	if filepath.Ext(cipd) == ".bat" {
		return exec.Command(lookup("cmd.exe"), append([]string{"/C", cipd}, arg...)...)
	}

	return exec.Command(cipd, arg...)
}

func lookup(bin string) string {
	if path, err := exec.LookPath(bin); err == nil {
		return path
	}
	return bin
}
