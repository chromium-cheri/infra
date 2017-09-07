// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"fmt"
	"net/http"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/server/router"

	"infra/monorail"
)

// ViolationNotifier is handler meant to notify about violation to audit
// policies by filing bugs in monorail.
//
// This can be run as a cron job or, for lower latency, at the end of the audit
// process.
func ViolationNotifier(rc *router.Context) {
	ctx, resp, req := rc.Context, rc.Writer, rc.Request
	repo := req.FormValue("repo")
	cfg, hasConfig := RuleMap[repo]
	if !hasConfig {
		http.Error(resp, fmt.Sprintf("No audit rules defined for %s", repo), 400)
		return
	}

	cfg.State = &RepoState{RepoURL: cfg.RepoURL()}
	if err := ds.Get(ctx, cfg.State); err != nil {
		http.Error(resp, fmt.Sprintf("The specified repository %s is not configured", repo), 400)
		return
	}

	// Tests would have previously set this to a mock monorail client.
	if cfg.monorailClient == nil {
		httpClient, err := getAuthenticatedHTTPClient(ctx)
		if err != nil {
			http.Error(resp, err.Error(), 500)
		}
		cfg.monorailClient = monorail.NewEndpointsClient(httpClient, cfg.MonorailAPIURL)
	}

	cfgk := ds.KeyForObj(ctx, cfg.State)

	cq := ds.NewQuery("RelevantCommit").Ancestor(cfgk).Eq("Status", auditCompletedWithViolation).Eq("IssueID", 0)
	ds.Run(ctx, cq, func(rc *RelevantCommit) {
		reportViolation(ctx, cfg, rc)
	})
}

// reportViolation checks if the failure has already been reported to monorail
// and files a new bug if it hasn't. If a bug already exists this function will
// try to add a comment and associate it to the bug.
func reportViolation(ctx context.Context, cfg *RepoConfig, rc *RelevantCommit) error {
	summary := fmt.Sprintf("Audit violation detected on %q", rc.CommitHash)
	if rc.IssueID == 0 {
		existingIssue, err := getIssueBySummary(ctx, cfg, summary)
		if err != nil {
			return err
		}

		if existingIssue == nil {
			rc.IssueID, err = postIssue(ctx, cfg, summary, resultText(cfg, rc, false))
			if err != nil {
				return err
			}

			err = ds.Put(ctx, rc)
			if err != nil {
				return err
			}
		} else {
			// The issue exists, but it's not associated with the
			// datastore entity for this commit.
			rc.IssueID = existingIssue.Id

			err = ds.Put(ctx, rc)
			if err != nil {
				return err
			}

			err = postComment(ctx, cfg, existingIssue, resultText(cfg, rc, true))
			if err != nil {
				return err
			}
		}
	}
	return nil
}
