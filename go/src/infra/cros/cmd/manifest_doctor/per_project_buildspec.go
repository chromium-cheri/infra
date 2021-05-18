// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	"infra/cros/internal/branch"
	"infra/cros/internal/gerrit"
	"infra/cros/internal/git"
	"infra/cros/internal/manifestutil"
	"infra/cros/internal/repo"
)

const (
	chromeInternalHost      = "chrome-internal.googlesource.com"
	manifestInternalProject = "chromeos/manifest-internal"
)

var (
	chromeInternalHostURL = "https://" + chromeInternalHost
)

type projectBuildspec struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	buildspec string
	project   string
}

func cmdProjectBuildspec(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "project-buildspec --buildspec=85/13277.0.0.xml --project_name=",
		ShortDesc: "Create a project-specific buildspec for a specific project/program and version",
		CommandRun: func() subcommands.CommandRun {
			b := &projectBuildspec{}
			b.authFlags = authcli.Flags{}
			b.authFlags.Register(b.GetFlags(), authOpts)
			b.Flags.StringVar(&b.buildspec, "buildspec", "",
				"Path to manifest within manifest-versions repo, relative to "+
					"https://chrome-internal.googlesource.com/chromeos/manifest-versions/+/HEAD/buildspecs/ "+
					"e.g. 85/13277.0.0.xml")
			b.Flags.StringVar(&b.project, "project", "",
				"Name of the project/program to create the project-specific buildspec for")
			return b
		}}
}

func (b *projectBuildspec) validate() error {
	if b.buildspec == "" {
		return fmt.Errorf("--buildspec required")
	}

	if b.project == "" {
		return fmt.Errorf("--project required")
	}

	return nil
}

func (b *projectBuildspec) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	flag.Parse()

	if err := b.validate(); err != nil {
		log.Printf("error validating args: %v", err)
		return 1
	}

	ctx := context.Background()
	authOpts, err := b.authFlags.Options()
	if err != nil {
		log.Print(err)
		return 2
	}
	authedClient, err := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts).Client()
	if err != nil {
		log.Print(err)
		return 3
	}

	if err := CreateProjectBuildspec(authedClient, b.buildspec, b.project); err != nil {
		log.Print(err)
		return 4
	}

	return 0
}

// CreateProjectBuildspec creates a project/program-specific buildspec as
// outlined in go/per-project-buildspecs.
func CreateProjectBuildspec(authedClient *http.Client, buildspec, projectPath string) error {
	buildspecInfo, err := branch.ParseBuildspec(buildspec)
	if err != nil {
		return err
	}
	ctx := context.Background()
	branches, err := gerrit.Branches(ctx, authedClient, chromeInternalHost, manifestInternalProject)
	if err != nil {
		return err
	}

	var releaseBranch string
	for branch := range branches {
		if strings.HasPrefix(branch, fmt.Sprintf("refs/heads/release-R%d-", buildspecInfo.ChromeBranch)) {
			releaseBranch = git.StripRefs(branch)
			break
		}
	}
	if releaseBranch == "" {
		return fmt.Errorf("release branch for R%d was not found", buildspecInfo.ChromeBranch)
	}

	// Make a shallow single-branch checkout of the appropriate project.
	workingDir, err := ioutil.TempDir("", "project-buildspec")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workingDir)

	projectCloneURL := fmt.Sprintf("%s/%s", chromeInternalHostURL, projectPath)
	err = git.Clone(projectCloneURL, workingDir, git.Depth(1), git.SingleBranch(), git.Branch(releaseBranch))
	if err != nil {
		return err
	}

	// Read the tip-of-branch manifest into memory.
	manifestPath := filepath.Join(workingDir, "local_manifest.xml")
	localManifest, err := repo.LoadManifestFromFileWithIncludes(manifestPath)
	if err != nil {
		return errors.Annotate(err, "error reading tip-of-branch manifest").Err()
	}

	// Download the internal buildspec using whatever branch_util uses.
	contents, err := gerrit.DownloadFileFromGitiles(ctx, authedClient, "chrome-internal.googlesource.com",
		"chromeos/manifest-versions", "HEAD", "buildspecs/"+buildspec)
	buildspecManifest, err := repo.ParseManifest([]byte(contents))
	if err != nil {
		return errors.Annotate(err, "error parsing buildspec manifest").Err()
	}

	// Create the project/program-specific buildspec.
	// The only failure mode is when the reference manifest is missing projects
	// which is acceptable in this context, so we ignore the error.
	manifestutil.PinManifestFromManifest(localManifest, buildspecManifest)

	// For now, just print the manifest to stdout.
	output, err := localManifest.ToBytes()
	if err != nil {
		return err
	}
	fmt.Printf("Project Buildspec:\n\n%s\n\n", string(output))

	// TODO(b:187795796): Upload to the appropriate GS bucket.

	return nil
}
