// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/cipd/client/cipd/template"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/exec"

	"infra/experimental/crderiveinputs/inputpb"
	"infra/experimental/crderiveinputs/inputs"
)

type Oracle struct {
	// NOTE: This is bad style in general. It's still bad style here, but this
	// object is confined to this 'main' module. If this ever gets refactored to
	// be used in a broader context, `ctx` should be pulled out as part of that
	// refactoring effort and passed instead to the leaf functions hung off of
	// Oracle and it's derived structs.
	ctx context.Context

	// path to local git oracle cache repo
	gitpath string
	// commits already fetched to gitpath
	commitsFetched stringset.Set

	cipdClient   cipd.Client
	cipdExpander template.Expander
}

type GitRepoOracle struct {
	URL string

	oracle *Oracle
}

func (o *Oracle) run(args ...string) error {
	c := exec.CommandContext(o.ctx, "git", args...)
	c.Dir = o.gitpath
	if err := c.Run(); err != nil {
		return errors.Annotate(err, "Oracle.run(%q)", args).Err()
	}
	return nil
}

func (o *Oracle) output(args ...string) (string, error) {
	c := exec.CommandContext(o.ctx, "git", args...)
	c.Dir = o.gitpath
	out, err := c.Output()
	if err != nil {
		return "", errors.Annotate(err, "Oracle.output(%q)", args).Err()
	}
	return string(out), err
}

func (o *Oracle) ResolveCIPD(src *inputpb.Sources, pkg, version string) error {
	expandPkg, err := o.cipdExpander.Expand(pkg)
	if err != nil {
		return err
	}
	pkgSrc := "pin"
	if expandPkg != pkg {
		pkgSrc = "crderiveinputs -cipd-{os,arch}"
	}

	pin, err := o.cipdClient.ResolveVersion(o.ctx, expandPkg, version)
	if err != nil {
		return err
	}
	verSrc := "pin"
	if pin.InstanceID != version {
		verSrc = o.cipdClient.Options().ServiceURL
	}

	inputs.AddCIPD(
		src,
		inputs.Resolved(pkg, pin.PackageName, pkgSrc),
		inputs.Resolved(version, pin.InstanceID, verSrc))

	return nil
}

func (o *Oracle) GitPinFromSource(src *inputpb.Sources) *GitPin {
	ret := &GitPin{
		o.GitRepo(src.Git.Repo),
		src.Git.Version.Resolved,
	}
	if ret.commit == "" {
		panic(fmt.Sprintf("Can not use GitPinFromSource for path %q - no resolved commit", src.Path))
	}
	return ret
}

func (o *Oracle) GitRepo(repoURL string) *GitRepoOracle {
	return &GitRepoOracle{repoURL, o}
}

func (ro *GitRepoOracle) catblob(commit, path string) (string, error) {
	// try the fast path first
	ret, err := ro.oracle.output("cat-file", "blob", fmt.Sprintf("%s:%s", commit, path))
	if err != nil {
		// we either need to fetch it, or this blob just doesn't exist
		// TODO: this is messy, reaching into oracle.commitsFetched directly here - refactor
		// this.
		if !ro.oracle.commitsFetched.Has(commit) {
			Logger.Infof("SLOW!!! - Fetching %s %s", ro.URL, commit)
			if err := ro.oracle.run("fetch", ro.URL, "--depth=1", "--filter=blob:none", commit); err != nil {
				return "", err
			}
			ro.oracle.commitsFetched.Add(commit)
			ret, err = ro.oracle.output("cat-file", "blob", fmt.Sprintf("%s:%s", commit, path))
		}
	}
	return ret, err
}

func (ro *GitRepoOracle) Pin(src *inputpb.Sources, rev string) (*GitPin, error) {
	var resolved string
	var source string
	switch parseRevision(rev) {
	case Commit:
		resolved = rev
		source = "pin"
	case ShortCommit:
		return nil, fmt.Errorf("truncated hashes not supported")
	default:
		Logger.Infof("Resolving %s %s", ro.URL, rev)
		args := []string{"ls-remote"}
		if strings.HasPrefix(rev, "refs/heads/") {
			args = append(args, "-h")
		} else if strings.HasPrefix(rev, "refs/tags/") {
			args = append(args, "-t")
		} else {
			Logger.Warningf("... SLOW!!! Revision doesn't start with refs/heads/ or refs/tags/ - scanning all remote refs")
		}
		args = append(args, ro.URL, rev)

		commit_refs, err := ro.oracle.output(args...)
		if err != nil {
			return nil, err
		}

		lines := strings.Split(strings.TrimSpace(commit_refs), "\n")
		if len(lines) == 0 {
			return nil, errors.Reason("No refs match %q", rev).Err()
		}
		if len(lines) > 1 {
			return nil, errors.Reason("Too many refs match %q", rev).Err()
		}

		resolved = strings.Split(lines[0], "\t")[0]
		source = "git remote"
		if resolved == "" {
			return nil, errors.Reason("unable to resolve %q %q", ro.URL, rev).Err()
		}
		Logger.Infof("... Got %q", resolved)
	}

	inputs.AddGitSource(src, ro.URL, inputs.Resolved(rev, resolved, source))
	return &GitPin{ro, resolved}, nil
}

type GitPin struct {
	ro     *GitRepoOracle
	commit string
}

func (gp *GitPin) CatBlob(path string) (string, error) {
	ret, err := gp.ro.catblob(gp.commit, path)
	if err != nil {
		return "", errors.Annotate(err, "cat-file blob %q %q %q", gp.ro.URL, gp.commit, path).Err()
	}
	return ret, nil
}

func NewOracle(ctx context.Context, args *Args) (*Oracle, error) {
	gitpath := filepath.Join(args.CacheDirectory, "oracle", "git")

	if err := os.MkdirAll(gitpath, 0700); err != nil {
		return nil, errors.Annotate(err, "creating cache directory").Err()
	}

	ret := &Oracle{ctx: ctx, gitpath: gitpath, commitsFetched: stringset.Set{}}
	if err := ret.run("init"); err != nil {
		return nil, err
	}

	LEAKY("assuming single CIPD ServiceURL")
	TODO("cipd oracle needs AuthenticatedClient")
	var err error
	ret.cipdClient, err = cipd.NewClient(cipd.ClientOptions{
		ServiceURL: "https://chrome-infra-packages.appspot.com",
		UserAgent:  cipd.UserAgent + " + crderiveinputs",
	})
	if err != nil {
		return nil, err
	}
	ret.cipdExpander = args.CIPDExpander()

	return ret, nil
}

type revisionType int

const (
	Commit revisionType = iota
	ShortCommit
	UnknownRevision
)

func parseRevision(rev string) revisionType {
	_, err := hex.DecodeString(rev)
	if err == nil {
		if len(rev) == 40 {
			return Commit
		}
		return ShortCommit
	}
	return UnknownRevision
}
