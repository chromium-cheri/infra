// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"path/filepath"

	"go.chromium.org/luci/cipd/client/cipd/platform"
	"go.chromium.org/luci/cipd/client/cipd/template"
	"go.chromium.org/luci/common/flag/stringmapflag"
)

type Args struct {
	CrCommit        string
	GclientStrVars  stringmapflag.Value
	GclientBoolVars boolmapflag
	CacheDirectory  string
	CIPDOS          string
	CIPDArch        string

	cipdExpander template.Expander
}

func (a *Args) CIPDExpander() template.Expander {
	ret := a.cipdExpander
	if ret == nil {
		ret = template.Expander{
			"os":       a.CIPDOS,
			"arch":     a.CIPDArch,
			"platform": fmt.Sprintf("%s-%s", a.CIPDOS, a.CIPDArch),
		}
		a.cipdExpander = ret
	}
	return ret
}

func parseArgs(args []string, cwd string) (*Args, error) {
	ret := &Args{}

	fs := flag.NewFlagSet("crderiveinputs", flag.ContinueOnError)
	fs.StringVar(
		&ret.CrCommit, "cr-commit", "refs/heads/main",
		"The commit/branch/tag of Chromium to generate an input manifest for. If a commit is given, must be a full commit hash."+
			" NOTE: 'HEAD' is hard-coded to refs/heads/main (otherwise ls-remote takes ~45s).")

	fs.StringVar(
		&ret.CacheDirectory, "cache", filepath.Join(cwd, "crderiveinputs.cache"),
		"Path to a directory to use to cache git objects and other temporary things (like gclient). "+
			"Will be created if it doesn't exist.")

	fs.StringVar(
		&ret.CIPDOS, "cipd-os", platform.CurrentOS(),
		"CIPD 'os' value to use.")

	fs.StringVar(
		&ret.CIPDArch, "cipd-arch", platform.CurrentArchitecture(),
		"CIPD 'arch' value to use.")

	fs.Var(&ret.GclientStrVars, "gclient-str",
		"Use to set gclient string argument (e.g. varname=value).")

	fs.Var(&ret.GclientBoolVars, "gclient-bool",
		"Use to set gclient bool arguments (e.g. varname=true, varname=false, varname (implies true)).")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	if ret.CrCommit == "HEAD" {
		ret.CrCommit = "refs/heads/main"
	}

	return ret, nil
}
