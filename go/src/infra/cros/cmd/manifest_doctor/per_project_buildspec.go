// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/gcloud/gs"

	"infra/cros/internal/branch"
	"infra/cros/internal/gerrit"
	"infra/cros/internal/manifestutil"
	"infra/cros/internal/repo"
)

const (
	chromeInternalHost      = "chrome-internal.googlesource.com"
	manifestInternalProject = "chromeos/manifest-internal"
)

type projectBuildspec struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	buildspec string
	project   string
}

func cmdProjectBuildspec(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "project-buildspec --buildspec=85/13277.0.0.xml --project_name=chromeos/project/galaxy/milkyway",
		ShortDesc: "Create a project-specific buildspec for a specific project/program and version",
		CommandRun: func() subcommands.CommandRun {
			b := &projectBuildspec{}
			b.authFlags = authcli.Flags{}
			b.authFlags.Register(b.GetFlags(), authOpts)
			b.Flags.StringVar(&b.buildspec, "buildspec", "",
				text.Doc(`
				Path to manifest within manifest-versions repo, relative to
				https://chrome-internal.googlesource.com/chromeos/manifest-versions/+/HEAD/buildspecs/
				e.g. 85/13277.0.0.xml`))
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
	// Common setup (argument validation, logging, etc.)
	ret := SetUp(b, a, args, env)
	if ret != 0 {
		return ret
	}

	ctx := context.Background()
	authOpts, err := b.authFlags.Options()
	if err != nil {
		LogErr(err.Error())
		return 2
	}
	authedClient, err := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts).Client()
	if err != nil {
		LogErr(err.Error())
		return 3
	}

	if err := b.CreateProjectBuildspec(authedClient); err != nil {
		LogErr(err.Error())
		return 4
	}

	return 0
}

// gsPath returns the appropriate GS path for the given project/version.
func gsPath(projectName, buildspec string) (gs.Path, error) {
	if strings.HasPrefix(projectName, "chromeos/project") {
		tokens := strings.Split(projectName, "/")
		bucket := fmt.Sprintf("chromeos-%s-%s", tokens[2], tokens[3])
		relPath := filepath.Join("buildspecs/", buildspec)
		return gs.MakePath(bucket, relPath), nil
	}
	// TODO(b:187795796): Add support for program repos, once GS buckets are
	// located/created.
	return "", fmt.Errorf("unsupported project name")
}

// writeFileToGS writes the specified data to the specified gs path.
var writeFileToGS = func(ctx context.Context, authedClient *http.Client, gsPath gs.Path, data []byte) error {
	gsClient, err := gs.NewProdClient(ctx, authedClient.Transport)
	if err != nil {
		return errors.Annotate(err, "new Google Storage client").Err()
	}

	gsWriter, err := gsClient.NewWriter(gsPath)
	if err != nil {
		return err
	}
	_, err = gsWriter.Write(data)
	if err != nil {
		return errors.Annotate(err, "error writing manifest to gs path %v", gsPath).Err()
	}

	if err := gsWriter.Close(); err != nil {
		if strings.Contains(err.Error(), "Error 404") {
			return fmt.Errorf("GS returned 404, are you sure that bucket %s exists?", gsPath.Bucket())
		}
		return errors.Annotate(err, "error writing manifest to gs path %v", gsPath).Err()
	}

	return nil
}

// CreateProjectBuildspec creates a project/program-specific buildspec as
// outlined in go/per-project-buildspecs.
func (b *projectBuildspec) CreateProjectBuildspec(authedClient *http.Client) error {
	buildspecInfo, err := branch.ParseBuildspec(b.buildspec)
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
			releaseBranch = branch
			break
		}
	}
	if releaseBranch == "" {
		return fmt.Errorf("release branch for R%d was not found", buildspecInfo.ChromeBranch)
	}

	// Download the local manifest for the appropriate project/branch.
	contents, err := gerrit.DownloadFileFromGitiles(ctx, authedClient, chromeInternalHost,
		b.project, releaseBranch, "local_manifest.xml")
	if err != nil {
		return errors.Annotate(err, "error downloading tip-of-branch manifest").Err()
	}
	localManifest, err := repo.ParseManifest([]byte(contents))
	if err != nil {
		return errors.Annotate(err, "error parsing tip-of-branch manifest").Err()
	}

	// Download the internal buildspec.
	contents, err = gerrit.DownloadFileFromGitiles(ctx, authedClient, chromeInternalHost,
		"chromeos/manifest-versions", "HEAD", "buildspecs/"+b.buildspec)
	if err != nil {
		return errors.Annotate(err, "error downloading buildspec manifest").Err()
	}
	buildspecManifest, err := repo.ParseManifest([]byte(contents))
	if err != nil {
		return errors.Annotate(err, "error parsing buildspec manifest").Err()
	}

	// Create the project/program-specific buildspec.
	// The only failure mode is when the reference manifest is missing projects
	// which is acceptable in this context, so we ignore the error.
	manifestutil.PinManifestFromManifest(localManifest, buildspecManifest)

	localManifestRaw, err := localManifest.ToBytes()
	if err != nil {
		return err
	}

	// Upload project buildspec to appropriate GS bucket.
	uploadPath, err := gsPath(b.project, b.buildspec)
	if err != nil {
		return err
	}

	if err := writeFileToGS(ctx, authedClient, uploadPath, localManifestRaw); err != nil {
		return err
	}

	return nil
}
