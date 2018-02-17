// Copyright 2018 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"golang.org/x/net/context"

	cipd_common "go.chromium.org/luci/cipd/client/cipd/common"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag/stringmapflag"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
)

func bundleCmd() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "bundle [options]",
		ShortDesc: "Bundles recipe repos",
		LongDesc: `This will create CIPD package bundles for each repo.

The CIPD package name will be '<package-name-prefix>/<repo>/_/<ref>'. If the
provided ref is symbolic (e.g. 'HEAD'), this will be resolved (HEAD usually
resolves to 'refs/heads/master' in most repos). For example a package name might
be:

  infra/recipe_bundles/chromium.googlesource.com/chromium/tools/build/_/refs/heads/master

The package will be tagged with 'git_revision:<repo_revision_pin>'. The package
will also have either the 'latest' or 'latest_pin' ref set, depending on what
version this tool was asked to check out. If you ask the tool to check out "HEAD",
it will move the "latest" ref. If you ask it to check out e.g. 'deadbeef', it will
move the "latest_pin" ref.
`,

		CommandRun: func() subcommands.CommandRun {
			ret := &cmdBundle{}
			ret.logCfg.Level = logging.Info
			ret.logCfg.AddFlags(&ret.Flags)

			ret.Flags.Var(&ret.reposInput, "r",
				`(repeatable) A `+"`"+`repospec`+"`"+` to bundle (e.g. 'host.name/to/repo').

	A git revision may be provided with an =, e.g. 'host.name/to/repo=deadbeef'.
	The revision must be either a full hexadecimal commit id, or it may be the literal
	'FETCH_HEAD' to indicate that the latest version should be used.

	If this revision lies on a ref other than 'HEAD', you may provide the
	ref to fetch after the revision by separating it with a comma, e.g.
	'host.name/to/repo=deadbeef,refs/other/thing'. Note that most repos configure
	'HEAD' to symlink to 'refs/heads/master'. See e.g.
	https://stackoverflow.com/a/8841024`)

			ret.Flags.StringVar(&ret.localDest, "local", "",
				`Set to a non-empty path, and this tool will produce CIPD packages in that local directory.
	Otherwise it will upload them to CIPD.`)

			ret.Flags.StringVar(&ret.workdir, "workdir", "./recipe_bundler",
				`Set where this tool should store its repo checkouts`)

			ret.Flags.StringVar(&ret.packageNamePrefix, "package-name-prefix", "infra/recipe_bundles",
				`Set to override the default CIPD package name prefix.`)

			ret.Flags.StringVar(&ret.cipd.serviceURL, "service-url", "",
				`Set to override the default CIPD service URL.`)

			return ret
		},
	}
}

type fetchSpec struct {
	revision string
	ref      string
}

func (f fetchSpec) isPinned() bool {
	return f.revision != "FETCH_HEAD"
}

type cmdBundle struct {
	subcommands.CommandRunBase

	logCfg logging.Config

	reposInput        stringmapflag.Value
	localDest         string
	workdir           string
	packageNamePrefix string
	cipd              cipdClient

	env subcommands.Env

	repos map[string]fetchSpec
}

func parseRepoInput(input stringmapflag.Value) (ret map[string]fetchSpec, err error) {
	ret = make(map[string]fetchSpec, len(input))
	for repo, fetchInfo := range input {
		if repo == "" {
			err = errors.New("repo URL is blank")
			return
		}
		var u *url.URL
		if u, err = url.Parse("https://" + repo); err != nil {
			err = errors.Annotate(err, "parsing repo %q", repo).Err()
			return
		}
		if strings.Contains(u.Host, ":") {
			err = errors.Reason("parsing repo %q: must not include scheme", repo).Err()
			return
		}
		if strings.HasSuffix(u.Path, ".git") {
			err = errors.Reason("parsing repo %q: must not end with .git", repo).Err()
			return
		}
		if strings.HasSuffix(u.Path, "/") {
			err = errors.Reason("parsing repo %q: must not end with slash", repo).Err()
			return
		}

		spec := fetchSpec{"FETCH_HEAD", "HEAD"}
		if fetchInfo != "" {
			switch toks := strings.SplitN(fetchInfo, ",", 2); {
			case len(toks) == 1:
				spec.revision = toks[0]
			case len(toks) == 2:
				spec.revision, spec.ref = toks[0], toks[1]
				if spec.ref != "HEAD" && !strings.HasPrefix(spec.ref, "refs/") {
					err = errors.Reason("parsing repo %q: ref must start with 'refs/', got %q", repo, spec.ref).Err()
					return
				}
			}
			if spec.revision != "FETCH_HEAD" {
				var decoded []byte
				if decoded, err = hex.DecodeString(spec.revision); err != nil {
					err = errors.Annotate(err, "parsing repo %q: bad revision", repo).Err()
					return
				}
				if len(decoded) != sha1.Size {
					err = errors.Reason("parsing repo %q: bad revision: wrong length", repo).Err()
					return
				}
			}
		}
		ret[repo] = spec
	}

	return
}

func (c *cmdBundle) parseFlags() (err error) {
	if len(c.reposInput) == 0 {
		return errors.New("no repos specified")
	}

	c.repos, err = parseRepoInput(c.reposInput)
	if err != nil {
		return errors.Annotate(err, "parsing repos").Err()
	}

	if c.localDest != "" {
		c.localDest, err = filepath.Abs(c.localDest)
		if err != nil {
			return errors.Annotate(err, "getting abspath of -local").Err()
		}
		if err = os.MkdirAll(c.localDest, 0777); err != nil {
			return errors.Annotate(err, "ensuring -local directory").Err()
		}
	}

	if err = cipd_common.ValidatePackageName(c.packageNamePrefix); err != nil {
		return errors.Annotate(err, "validating -package-name-prefix").Err()
	}

	if c.workdir, err = filepath.Abs(c.workdir); err != nil {
		return errors.Annotate(err, "resolving workdir").Err()
	}

	return nil
}

func (c *cmdBundle) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := c.logCfg.Set(cli.GetContext(a, c, env))
	c.env = env

	if err := c.parseFlags(); err != nil {
		logging.WithError(err).Errorf(ctx, "parsing flags")
		return 1
	}

	if err := c.run(ctx); err != nil {
		logging.WithError(err).Errorf(ctx, "failed")
		return 1
	}
	return 0
}

var pathSquisher = strings.NewReplacer(
	"/", "_",
	"\\", "_",
)

func (c *cmdBundle) mkRepoDirs(repoName string) (repo, bundleDir string, err error) {
	base := filepath.Join(c.workdir, pathSquisher.Replace(repoName))
	repo = filepath.Join(base, "repo")
	bundleDir = filepath.Join(base, "bndl")

	if err = os.MkdirAll(string(repo), 0777); err != nil {
		return
	}

	if _, err := os.Stat(bundleDir); err == nil {
		err = os.RemoveAll(bundleDir)
	}
	if err == nil {
		err = os.MkdirAll(bundleDir, 0777)
	}
	return
}

func (c *cmdBundle) run(ctx context.Context) error {
	return parallel.FanOutIn(func(ch chan<- func() error) {
		for repoName, spec := range c.repos {
			repoName, spec := repoName, spec
			ch <- func() error {
				repoDir, bundleDir, err := c.mkRepoDirs(repoName)
				repo := gitRepo{repoDir, repoName}
				if err != nil {
					return errors.Annotate(err, "making repo dirs").Err()
				}
				ctx := logging.SetField(ctx, "repo", repoName)

				// ha!
				gotRevision := ""
				spec.ref, err = repo.resolveRef(ctx, spec.ref)

				pkgName := fmt.Sprintf("%s/%s/_/%s", c.packageNamePrefix, repoName, spec.ref)
				if err := cipd_common.ValidatePackageName(pkgName); err != nil {
					panic(errors.Reason("bug: %q doesn't result in a valid CIPD package", repoName).Err())
				}
				pkgVers := ""

				if spec.isPinned() {
					gotRevision = spec.revision
					pkgVers = "git_revision:" + gotRevision
				}

				checkAndExit := func() (bool, error) {
					if c.localDest == "" && c.cipd.serverQuiet(ctx, "resolve", pkgName, "-version", pkgVers) == nil {
						logging.Infof(ctx, "CIPD already has `%s %s`", pkgName, pkgVers)
						if spec.isPinned() {
							return true, c.cipd.server(ctx, "set-ref", pkgName, "-ref", "latest_pin", "-version", pkgVers)
						}
						return true, nil
					}
					return false, nil
				}
				if exit, err := checkAndExit(); exit {
					return err
				}

				// Get initial repo checkout
				logging.Infof(ctx, "fetching: %v", spec)
				if err = repo.git(ctx, "init"); err == nil {
					if err = repo.ensureFetched(ctx, spec); err == nil {
						if err = repo.git(ctx, "checkout", spec.revision); err == nil {
							gotRevision, err = repo.currentRevision(ctx)
						}
					}
				}
				if err != nil {
					return err
				}
				logging.Infof(ctx, "got revision: %q", gotRevision)
				pkgVers = "git_revision:" + gotRevision

				if exit, err := checkAndExit(); exit {
					return err
				}

				// recipes spec+bundle
				logging.Infof(ctx, "recipes fetch + bundle")
				var r recipes
				if r, err = newRecipes(repoDir); err == nil {
					if err = r.run(ctx, "fetch"); err == nil {
						err = r.run(ctx, "bundle", "--destination", bundleDir)
					}
				}
				logging.Infof(ctx, "finished bundling")

				// package or package+upload
				if err == nil {
					if c.localDest != "" {
						pkgFile := fmt.Sprintf("%s_%s.zip", pathSquisher.Replace(pkgName), gotRevision)
						err = c.cipd.local(ctx, "pkg-build",
							"-name", pkgName,
							"-in", bundleDir,
							"-out", filepath.Join(c.localDest, pkgFile),
						)
						logging.Infof(ctx, "finished cipd pkg-build: %q", pkgFile)
					} else {
						ref := "latest"
						if spec.isPinned() {
							ref = "latest_pin"
						}
						err = c.cipd.server(ctx,
							"create",
							"-name", pkgName,
							"-in", bundleDir,
							"-tag", pkgVers,
							"-ref", ref)
						logging.Infof(ctx, "finished cipd create: `%s %s`", pkgName, pkgVers)
					}
				}

				return err
			}
		}
	})
}
