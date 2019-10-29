// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package git

import (
	"fmt"
	"net/http"

	gerritapi "go.chromium.org/luci/common/api/gerrit"
	gitilesapi "go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/gerrit"
	"go.chromium.org/luci/common/proto/gitiles"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
	"golang.org/x/net/context"
)

const gerritHost = "chrome-internal-review.googlesource.com"
const gitilesHost = "chrome-internal.googlesource.com"
const svProject = "chromeos/infra/config"
const svBranch = "master"
const svPath = "lab_platform/stable_version_data/stable_versions.json"

// C includes clients required for inventory changes.
type C struct {
	gerritC  gerrit.GerritClient
	gitilesC gitiles.GitilesClient
	gi       gerritInfo
}

type gerritInfo struct {
	project   string
	branch    string
	latestSHA string
}

// Init gerrit & gitiles clients.
func (c *C) Init(ctx context.Context, hc *http.Client) error {
	gerritC, err := gerritapi.NewRESTClient(hc, gerritHost, true)
	if err != nil {
		return err
	}
	gitilesC, err := gitilesapi.NewRESTClient(hc, gitilesHost, true)
	if err != nil {
		return err
	}
	c.gerritC = gerritC
	c.gitilesC = gitilesC
	latestSHA1, err := fetchLatestSHA1(ctx, c.gitilesC, svProject, svBranch)
	if err != nil {
		return err
	}
	c.gi = gerritInfo{
		project:   svProject,
		branch:    svBranch,
		latestSHA: latestSHA1,
	}
	return nil
}

// Download file by a given path.
func (c *C) Download(ctx context.Context, path string) (string, error) {
	req := &gitiles.DownloadFileRequest{
		Project:    c.gi.project,
		Committish: c.gi.latestSHA,
		Path:       path,
		Format:     gitilespb.DownloadFileRequest_TEXT,
	}
	res, err := c.gitilesC.DownloadFile(ctx, req)
	if err != nil {
		return "", err
	}
	if res == nil {
		panic(fmt.Sprintf("gitiles.DownloadFile unexpectedly returned nil on success path (%s)", path))
	}
	return res.Contents, nil
}

func fetchLatestSHA1(ctx context.Context, gc gitiles.GitilesClient, project string, branch string) (string, error) {
	resp, err := gc.Log(ctx, &gitiles.LogRequest{
		Project:    project,
		Committish: fmt.Sprintf("refs/heads/%s", branch),
		PageSize:   1,
	})
	if err != nil {
		return "", errors.Annotate(err, "fetch sha1 for %s branch of %s", branch, project).Err()
	}
	if len(resp.Log) == 0 {
		return "", fmt.Errorf("fetch sha1 for %s branch of %s: empty git-log", branch, project)
	}
	return resp.Log[0].GetId(), nil
}
