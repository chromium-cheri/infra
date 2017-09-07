// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/server/auth"

	"infra/monorail"
)

// TODO(robertocn): Move this to the gitiles library.
const (
	gitilesScope = "https://www.googleapis.com/auth/gerritcodereview"
	emailScope   = "https://www.googleapis.com/auth/userinfo.email"
)

type gerritClientInterface interface {
	GetChangeDetails(context.Context, string, []string) (*gerrit.Change, error)
	ChangeQuery(context.Context, gerrit.ChangeQueryRequest) ([]*gerrit.Change, bool, error)
}

type gitilesClientInterface interface {
	LogForward(context.Context, string, string, string) ([]gitiles.Commit, error)
	Log(context.Context, string, string, int) ([]gitiles.Commit, error)
}

// getGitilesClient creates a new gitiles client bound to a new http client
// that is bound to an authenticated transport.
func getGitilesClient(ctx context.Context) (*gitiles.Client, error) {
	httpClient, err := getAuthenticatedHTTPClient(ctx)
	if err != nil {
		return nil, err
	}
	return &gitiles.Client{Client: httpClient}, nil
}

func getAuthenticatedHTTPClient(ctx context.Context) (*http.Client, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(gitilesScope, emailScope))
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: t}, nil
}

func getIssueBySummary(ctx context.Context, cfg *RepoConfig, s string) (*monorail.Issue, error) {
	req := &monorail.IssuesListRequest{
		ProjectId: cfg.MonorailProject,
		Can:       monorail.IssuesListRequest_ALL,
		Q:         s,
	}
	resp, err := cfg.monorailClient.IssuesList(ctx, req)
	if err != nil {
		return nil, err
	}
	for _, iss := range resp.Items {
		if iss.Summary == s {
			return iss, nil
		}
	}
	return nil, nil
}

func postComment(ctx context.Context, cfg *RepoConfig, i *monorail.Issue, c string) error {
	for _, st := range []string{
		monorail.StatusFixed,
		monorail.StatusVerified,
		monorail.StatusDuplicate,
		monorail.StatusWontFix,
		monorail.StatusArchived,
	} {
		if i.Status == st {
			return fmt.Errorf("Issue %d is already closed with status %s", i.Id, st)
		}
	}
	req := &monorail.InsertCommentRequest{
		Comment: &monorail.InsertCommentRequest_Comment{
			Content: c,
		},
		Issue: &monorail.IssueRef{
			IssueId:   i.Id,
			ProjectId: cfg.MonorailProject,
		},
	}
	_, err := cfg.monorailClient.InsertComment(ctx, req)
	return err
}

func postIssue(ctx context.Context, cfg *RepoConfig, s, d string) (int32, error) {
	iss := &monorail.Issue{
		Description: d,
		Components:  []string{cfg.MonorailComponent},
		Labels:      cfg.MonorailLabels,
		Status:      monorail.StatusUntriaged,
		Summary:     s,
	}

	req := &monorail.InsertIssueRequest{
		ProjectId: cfg.MonorailProject,
		Issue:     iss,
		SendEmail: true,
	}

	resp, err := cfg.monorailClient.InsertIssue(ctx, req)
	if err != nil {
		return 0, err
	}
	return resp.Issue.Id, nil
}

func issueFromID(ctx context.Context, cfg *RepoConfig, ID int32) (*monorail.Issue, error) {
	req := &monorail.IssuesListRequest{
		ProjectId: cfg.MonorailProject,
		Can:       monorail.IssuesListRequest_ALL,
		Q:         strconv.Itoa(int(ID)),
	}
	resp, err := cfg.monorailClient.IssuesList(ctx, req)
	if err != nil {
		return nil, err
	}
	for _, iss := range resp.Items {
		if iss.Id == ID {
			return iss, nil
		}
	}
	return nil, fmt.Errorf("could not find an issue with ID %d", ID)
}

func resultText(cfg *RepoConfig, rc *RelevantCommit, issueExists bool) string {
	rows := []string{}
	for _, rr := range rc.Result {
		row := ""
		switch rr.RuleResultStatus {
		case rulePassed:
			row = fmt.Sprintf("%s PASSED", rr.RuleName)
		case ruleFailed:
			row = fmt.Sprintf("%s FAILED (%s)", rr.RuleName, rr.Message)
		case ruleSkipped:
			row = fmt.Sprintf("%s was SKIPPED", rr.RuleName)
		}
		rows = append(rows, row)
	}

	results := fmt.Sprintf("Here's a summary of the rules that were executed: \n%s",
		strings.Join(rows, "\n"))

	if issueExists {
		return results
	}

	description := "An audit of the git repository at %q found at least one violation when auditing" +
		" commit %s created by %s and committed by %s.\n\n%s"

	return fmt.Sprintf(description, cfg.RepoURL, rc.CommitHash, rc.AuthorAccount, rc.CommitterAccount, results)

}
