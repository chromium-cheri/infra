// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package upstreamclient

import (
	"fmt"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	gerritapi "go.chromium.org/luci/common/api/gerrit"
	gitilesapi "go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/proto/gerrit"
	"go.chromium.org/luci/common/proto/gitiles"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
	"go.chromium.org/luci/common/retry/transient"
	"golang.org/x/net/context"
	"net/http"
)

const gerritHost = "chrome-internal-review.googlesource.com"
const gitilesHost = "chrome-internal.googlesource.com"

// C includes clients required for inventory changes.
type C struct {
	gerritC  gerrit.GerritClient
	gitilesC gitiles.GitilesClient
}

func fetchLatestSHA1(ctx context.Context, c *C, project string, branch string) (string, error) {
	resp, err := c.gitilesC.Log(ctx, &gitiles.LogRequest{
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

// createC creates an inventory client with gerrit & gitiles clients.
func createC(hc *http.Client) (*C, error) {
	gerritC, err := gerritapi.NewRESTClient(hc, gerritHost, true)
	if err != nil {
		return nil, err
	}
	gitilesC, err := gitilesapi.NewRESTClient(hc, gitilesHost, true)
	if err != nil {
		return nil, err
	}
	return &C{
		gerritC:  gerritC,
		gitilesC: gitilesC,
	}, nil
}

// GetPath gets the contents associated with a path in a gerrit repo somewhere
func GetPath(ctx context.Context, c *C, project string, branch string, path string) (string, error) {
	sha1, err := fetchLatestSHA1(ctx, c, project, branch)
	if err != nil {
		return "", errors.Annotate(err, "fetch sha").Err()
	}
	req := &gitiles.DownloadFileRequest{
		Project:    project,
		Committish: sha1,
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

// PutPath associates new contents with a path in a gerrit repo
// it creates a change object and populates it with the new path->content mapping
// then submits the CL.
func PutPath(ctx context.Context, c *C, project string, branch string, path string, contents string, subject string) error {
	sha1, err := fetchLatestSHA1(ctx, c, project, branch)
	if err != nil {
		return errors.Annotate(err, "fetch sha").Err()
	}
	changeInfo, err := c.gerritC.CreateChange(ctx, &gerrit.CreateChangeRequest{
		Project:    project,
		Ref:        branch,
		Subject:    subject,
		BaseCommit: sha1,
	})
	if err != nil {
		return errors.Annotate(err, "create change").Err()
	}
	_, err = c.gerritC.ChangeEditFileContent(ctx, &gerrit.ChangeEditFileContentRequest{
		Number:   changeInfo.Number,
		Project:  changeInfo.Project,
		FilePath: path,
		Content:  []byte(contents),
	})
	if err != nil {
		return errors.Annotate(err, "change edit file content").Err()
	}
	if err := submitChange(ctx, c, changeInfo); err != nil {
		return errors.Annotate(err, "submit change").Err()
	}
	return nil
}

func newHTTPClient(ctx context.Context, f *authcli.Flags) (*http.Client, error) {
	o, err := f.Options()
	if err != nil {
		return nil, errors.Annotate(err, "failed to get auth options").Err()
	}
	a := auth.NewAuthenticator(ctx, auth.OptionalLogin, o)
	c, err := a.Client()
	if err != nil {
		return nil, errors.Annotate(err, "failed to create HTTP client").Err()
	}
	return c, nil
}

// NewUpstreamClient produces a combined gerrit/gitiles client using a context
// and command lines flags
func NewUpstreamClient(ctx context.Context, f *authcli.Flags) (*C, error) {
	httpClient, err := newHTTPClient(ctx, f)
	if err != nil {
		return nil, err
	}
	return createC(httpClient)
}

// TODO(gregorynisbet): add retries
func submitChange(ctx context.Context, c *C, changeInfo *gerrit.ChangeInfo) error {
	if _, err := c.gerritC.ChangeEditPublish(ctx, &gerrit.ChangeEditPublishRequest{
		Number:  changeInfo.Number,
		Project: changeInfo.Project,
	}); err != nil {
		return err
	}

	ci, err := c.gerritC.GetChange(ctx, &gerrit.GetChangeRequest{
		Number:  changeInfo.Number,
		Options: []gerrit.QueryOption{gerrit.QueryOption_CURRENT_REVISION},
	})
	if err != nil {
		return err
	}

	if _, err = c.gerritC.SetReview(ctx, &gerrit.SetReviewRequest{
		Number:     changeInfo.Number,
		Project:    changeInfo.Project,
		RevisionId: ci.CurrentRevision,
		Labels: map[string]int32{
			"Code-Review": 2,
			"Verified":    1,
		},
	}); err != nil {
		return err
	}

	newCI, err := c.gerritC.SubmitChange(ctx, &gerrit.SubmitChangeRequest{
		Number:  changeInfo.Number,
		Project: changeInfo.Project,
	})
	if err != nil {
		// Mark this error as transient so that the operation will be retried.
		// Errors in submit are mostly caused because of conflict with a concurrent
		// change to the inventory.
		return errors.Annotate(err, "commit file contents").Tag(transient.Tag).Err()
	}

	fmt.Printf("change number: %d\n", newCI.Number)

	return nil
}
