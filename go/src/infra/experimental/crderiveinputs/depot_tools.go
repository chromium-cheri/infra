// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"path"
	"strings"

	"infra/experimental/crderiveinputs/inputpb"
	"infra/experimental/crderiveinputs/inputs"

	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/cipd/client/cipd/template"
	"go.chromium.org/luci/common/errors"
)

func ResolveDepotTools(args *Args, manifest *inputpb.Manifest, oracle *Oracle) error {
	dt := oracle.GitRepo("https://chromium.googlesource.com/chromium/tools/depot_tools")
	pin, err := dt.Pin(inputs.Sources(manifest, "depot_tools"), "refs/heads/main")
	if err != nil {
		return err
	}

	LEAKY("assuming cipd_manifest.{txt,versions} in depot_tools")

	cmRaw, err := pin.CatBlob("cipd_manifest.txt")
	if err != nil {
		return err
	}
	cm, err := ensure.ParseFile(strings.NewReader(cmRaw))
	if err != nil {
		return err
	}
	versRaw, err := pin.CatBlob("cipd_manifest.versions")
	if err != nil {
		return err
	}
	vers, err := ensure.ParseVersionsFile(strings.NewReader(versRaw))
	if err != nil {
		return err
	}

	SBOM("assuming all packages in depot_tools/cipd_manifest.txt are needed")
	LEAKY("assuming depot_tools/.cipd_bin subdirectory for CIPD packages")

	// TODO - abstract/refactor the cipd resolution process
	for subdir, pkgs := range cm.PackagesBySubdir {
		subdir, err = args.CIPDExpander().Expand(subdir)
		if err != nil {
			return errors.Annotate(err, "expanding cipd_manifest.txt subdir %q in depot_tools", subdir).Err()
		}

		for _, pkg := range pkgs {
			expPkg, err := pkg.Expand(args.CIPDExpander())
			if err == template.ErrSkipTemplate {
				continue
			} else if err != nil {
				return errors.Annotate(err, "expanding cipd_manifest.txt %q in depot_tools", pkg).Err()
			}

			resolved, err := vers.ResolveVersion(expPkg, pkg.UnresolvedVersion)
			if err != nil {
				return errors.Annotate(err, "resolving cipd_manifest.txt %q %q in depot_tools", expPkg, pkg.UnresolvedVersion).Err()
			}

			pth := "depot_tools/.cipd_bin"
			if subdir != "" {
				pth = path.Join(pth, subdir)
			}
			inputs.AddCIPD(inputs.Sources(manifest, pth),
				inputs.Resolved(pkg.PackageTemplate, resolved.PackageName, "crderiveinputs -cipd-{os,arch}"),
				inputs.Resolved(pkg.UnresolvedVersion, resolved.InstanceID, "depot_tools/cipd_manifest.versions"))
		}
	}

	LEAKY("assuming depot_tools/.vpython3 virtualenv spec")
	TODO("pin depot_tools/.vpython3")

	return nil
}
