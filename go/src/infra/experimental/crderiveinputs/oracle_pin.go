// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/hex"
	"fmt"
	"path"
	"strings"

	"go.chromium.org/luci/cipd/client/cipd/ensure"
	"go.chromium.org/luci/cipd/client/cipd/template"
	"go.chromium.org/luci/cipd/common"
	"go.chromium.org/luci/common/errors"

	"infra/experimental/crderiveinputs/inputs"
)

func (o *Oracle) PinCipdEnsureFile(root, ensureFile string) error {
	cmRaw, err := o.ReadFullString(ensureFile)
	if err != nil {
		return err
	}
	cm, err := ensure.ParseFile(strings.NewReader(cmRaw))
	if err != nil {
		return err
	}

	var verFilePath string
	var vers *ensure.VersionsFile
	if cm.ResolvedVersions != "" {
		verFilePath = path.Join(path.Dir(ensureFile), cm.ResolvedVersions)
		versRaw, err := o.ReadFullString(verFilePath)
		if err != nil {
			return err
		}
		verFile, err := ensure.ParseVersionsFile(strings.NewReader(versRaw))
		if err != nil {
			return err
		}
		vers = &verFile
	}

	for subdir, pkgs := range cm.PackagesBySubdir {
		subdir, err := o.cipdExpander.Expand(subdir)
		if err != nil {
			return err
		}

		for _, pkg := range pkgs {
			pth := root
			if subdir != "" {
				pth = path.Join(pth, subdir)
			}
			if err := o.PinCipd(pth, pkg.PackageTemplate, pkg.UnresolvedVersion, vers, verFilePath); err != nil {
				return err
			}
		}
	}

	return nil
}

func (o *Oracle) PinCipd(path, pkg, version string, verFile *ensure.VersionsFile, verFilePath string) error {
	expandPkg, err := o.cipdExpander.Expand(pkg)
	if err == template.ErrSkipTemplate {
		Logger.Infof("Skipping CIPD due to template parameters: %q %s (%s)", path, pkg, version)
		return nil
	}
	if err != nil {
		return err
	}

	pkgSrc := "pin"
	if expandPkg != pkg {
		pkgSrc = "crderiveinputs -cipd-{os,arch}"
	}

	var verSrc string
	var pin common.Pin
	if verFile != nil {
		if pin, err = verFile.ResolveVersion(expandPkg, version); err != nil {
			return err
		}
		verSrc = verFilePath
		if pin.InstanceID == version {
			verSrc = "pin"
		}
	} else {
		if pin, err = o.cipdClient.ResolveVersion(o.ctx, expandPkg, version); err != nil {
			return err
		}
		verSrc = "pin"
		if pin.InstanceID != version {
			verSrc = o.cipdClient.Options().ServiceURL
		}
	}

	inputs.AddCIPD(
		inputs.GetSource(o.manifest, path),
		inputs.Resolved(pkg, pin.PackageName, pkgSrc),
		inputs.Resolved(version, pin.InstanceID, verSrc))

	return nil
}

type gitRevisionType int

const (
	Commit gitRevisionType = iota
	ShortCommit
	UnknownRevision
)

func parseGitRevision(rev string) gitRevisionType {
	_, err := hex.DecodeString(rev)
	if err == nil {
		if len(rev) == 40 {
			return Commit
		}
		return ShortCommit
	}
	return UnknownRevision
}

func (o *Oracle) PinGit(path, URL, rev string) error {
	var resolved string
	var source string
	switch parseGitRevision(rev) {
	case Commit:
		resolved = rev
		source = "pin"
	case ShortCommit:
		return fmt.Errorf("truncated hashes not supported")
	default:
		Logger.Infof("Resolving %s %s", URL, rev)
		args := []string{"ls-remote"}
		if strings.HasPrefix(rev, "refs/heads/") {
			args = append(args, "-h")
		} else if strings.HasPrefix(rev, "refs/tags/") {
			args = append(args, "-t")
		} else {
			Logger.Warningf("... SLOW!!! Revision doesn't start with refs/heads/ or refs/tags/ - scanning all remote refs")
		}
		args = append(args, URL, rev)

		commit_refs, err := o.gitOutput(args...)
		if err != nil {
			return err
		}

		lines := strings.Split(strings.TrimSpace(commit_refs), "\n")
		if len(lines) == 0 {
			return errors.Reason("No refs match %q", rev).Err()
		}
		if len(lines) > 1 {
			return errors.Reason("Too many refs match %q", rev).Err()
		}

		resolved = strings.Split(lines[0], "\t")[0]
		source = "git remote"
		if resolved == "" {
			return errors.Reason("unable to resolve %q %q", URL, rev).Err()
		}
		Logger.Infof("... Got %q", resolved)
	}

	inputs.AddGitSource(inputs.GetSource(o.manifest, path), URL, inputs.Resolved(rev, resolved, source))
	return nil
}
