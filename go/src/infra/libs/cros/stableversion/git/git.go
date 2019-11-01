// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package git

import (
	"fmt"
	"net/http"

	"go.chromium.org/luci/auth/client/authcli"
	gerritapi "go.chromium.org/luci/common/api/gerrit"
	gitilesapi "go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	gerritpb "go.chromium.org/luci/common/proto/gerrit"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/common/retry/transient"
	"golang.org/x/net/context"
	"infra/libs/cros/stableversion/common"
)

// Client consists of resources needed for querying gitiles and
// gerrit
type Client struct {
	GerritC     gerritpb.GerritClient
	GitilesC    gitilespb.GitilesClient
	GerritHost  string
	GitilesHost string
	Project     string
	Branch      string
	LatestSHA1  string
}

// NewClient produces a new client using only simple types available in a command line context
func NewClient(ctx context.Context, f *authcli.Flags, gerritHost string, gitilesHost string, project string, branch string) (*Client, error) {
	if err := validateNewClientParams(gerritHost, gitilesHost, project, branch); err != nil {
		return nil, err
	}
	client := &Client{}
	hc, err := common.NewHTTPClient(ctx, f)
	if err != nil {
		return nil, err
	}
	if err := client.Init(ctx, hc, gerritHost, gitilesHost, project, branch); err != nil {
		return nil, err
	}
	return client, err
}

// CombinedClient is a factory function for creating and initializing a new client given a gerrit and gitiles client
func CombinedClient(ctx context.Context, gerritClient gerritpb.GerritClient, gitilesClient gitilespb.GitilesClient, project string) (*Client, error) {
	out := &Client{GerritC: gerritClient, GitilesC: gitilesClient, Project: project}
	var err error
	out.LatestSHA1, err = fetchLatestSHA1(ctx, out)
	if err != nil {
		return nil, err
	}
	return out, err
}

// Init takes an http Client, hostnames, a project name, and a branch and populates the fields of the client
func (c *Client) Init(ctx context.Context, hc *http.Client, gerritHost string, gitilesHost string, project string, branch string) error {
	var err error
	c.Project = project
	c.Branch = branch
	c.GerritC, err = gerritapi.NewRESTClient(hc, gerritHost, true)
	if err != nil {
		return err
	}
	c.GitilesC, err = gitilesapi.NewRESTClient(hc, gitilesHost, true)
	if err != nil {
		return err
	}
	c.LatestSHA1, err = fetchLatestSHA1(ctx, c)
	if err != nil {
		return err
	}
	return nil
}

// GetFile returns the contents of the file located at a given path within the project
func (c *Client) GetFile(ctx context.Context, path string) (string, error) {
	if c.LatestSHA1 == "" {
		return "", fmt.Errorf("Client::GetFile: stableversion git client not initialized")
	}
	req := &gitilespb.DownloadFileRequest{
		Project:    c.Project,
		Committish: c.LatestSHA1,
		Path:       path,
		Format:     gitilespb.DownloadFileRequest_TEXT,
	}
	res, err := c.GitilesC.DownloadFile(ctx, req)
	if err != nil {
		return "", err
	}
	if res == nil {
		panic(fmt.Sprintf("gitiles.DownloadFile unexpectedly returned nil on success path (%s)", path))
	}
	return res.Contents, nil
}

// PutFile associates new contents with a path in a gerrit repo
// it creates a change object and populates it with the new path->content mapping
// then submits the CL.
func (c *Client) PutFile(ctx context.Context, path string, contents string, subject string) (string, error) {
	if c.LatestSHA1 == "" {
		return "", fmt.Errorf("Client::PutFile: stableversion git client not initialized")
	}
	changeInfo, err := c.GerritC.CreateChange(ctx, &gerritpb.CreateChangeRequest{
		Project:    c.Project,
		Ref:        c.Branch,
		Subject:    subject,
		BaseCommit: c.LatestSHA1,
	})
	if err != nil {
		return "", errors.Annotate(err, "create change").Err()
	}
	_, err = c.GerritC.ChangeEditFileContent(ctx, &gerritpb.ChangeEditFileContentRequest{
		Number:   changeInfo.Number,
		Project:  changeInfo.Project,
		FilePath: path,
		Content:  []byte(contents),
	})
	if err != nil {
		return "", errors.Annotate(err, "change edit file content").Err()
	}
	out, err := c.SubmitChange(ctx, changeInfo)
	if err != nil {
		return "", errors.Annotate(err, "submit change").Err()
	}
	return out, err
}

// SubmitChange takes a change and submits it, returns a message string upon success
func (c *Client) SubmitChange(ctx context.Context, changeInfo *gerritpb.ChangeInfo) (string, error) {
	if _, err := c.GerritC.ChangeEditPublish(ctx, &gerritpb.ChangeEditPublishRequest{
		Number:  changeInfo.Number,
		Project: changeInfo.Project,
	}); err != nil {
		return "", err
	}
	ci, err := c.GerritC.GetChange(ctx, &gerritpb.GetChangeRequest{
		Number:  changeInfo.Number,
		Options: []gerritpb.QueryOption{gerritpb.QueryOption_CURRENT_REVISION},
	})
	if err != nil {
		return "", err
	}

	if _, err = c.GerritC.SetReview(ctx, &gerritpb.SetReviewRequest{
		Number:     changeInfo.Number,
		Project:    changeInfo.Project,
		RevisionId: ci.CurrentRevision,
		Labels: map[string]int32{
			"Code-Review": 2,
			"Verified":    1,
		},
	}); err != nil {
		return "", err
	}

	newCI, err := c.GerritC.SubmitChange(ctx, &gerritpb.SubmitChangeRequest{
		Number:  changeInfo.Number,
		Project: changeInfo.Project,
	})
	if err != nil {
		// Mark this error as transient so that the operation will be retried.
		// Errors in submit are mostly caused because of conflict with a concurrent
		// change to the inventory.
		return "", errors.Annotate(err, "commit file contents").Tag(transient.Tag).Err()
	}

	return fmt.Sprintf("change number: %d\n", newCI.Number), nil
}

func fetchLatestSHA1(ctx context.Context, c *Client) (string, error) {
	resp, err := c.GitilesC.Log(ctx, &gitilespb.LogRequest{
		Project:    c.Project,
		Committish: fmt.Sprintf("refs/heads/%s", c.Branch),
		PageSize:   1,
	})
	if err != nil {
		return "", errors.Annotate(err, "fetch sha1 for %s branch of %s", c.Branch, c.Project).Err()
	}
	if len(resp.Log) == 0 {
		return "", fmt.Errorf("fetch sha1 for %s branch of %s: empty git-log", c.Branch, c.Project)
	}
	return resp.Log[0].GetId(), nil
}

func validateNewClientParams(gerritHost string, gitilesHost string, project string, branch string) error {
	if gerritHost == "" {
		return fmt.Errorf("gerritHost cannot be empty")
	}
	if gitilesHost == "" {
		return fmt.Errorf("gitilesHost cannot be empty")
	}
	if project == "" {
		return fmt.Errorf("project cannot be empty")
	}
	if branch == "" {
		return fmt.Errorf("branch cannot be empty")
	}
	return nil
}
