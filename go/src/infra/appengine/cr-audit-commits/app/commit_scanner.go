// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"encoding/json"
	"net/http"
	"net/url"

	"golang.org/x/net/context"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/taskqueue"
	"go.chromium.org/luci/server/router"

	"infra/appengine/cr-audit-commits/commitlog"
)

// commitScanner is a handler function that gets the list of new commits and
// if they are eithered authored or committed by an account defined in RuleMap
// (see rules.go), records details about them and schedules detailed audits.
//
// It expects the 'repo' parameter containing a url to a valid gitiles-enabled
// git repository and branch.
// e.g. "https://chromium.googlesource.com/infra/infra/+/master"
//
// The handler uses this url as a key to retrieve the state of the last run
// from the datastore and resume the git log from the last known commit.
//
// Returns 200 http status if no errors occur.
func commitScanner(rc *router.Context) {
	ctx, resp, req := rc.Context, rc.Writer, rc.Request
	repo := req.FormValue("repo")
	rev := req.FormValue("starting_revision")
	c := new(RepoConfig)
	ck := datastore.NewKey(ctx, "RepoConfig", repo, 0, nil)
	// Read-only transaction.
	err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		// Note: ctx shadowed.
		return datastore.Get(ctx, ck, c)
	}, nil)
	if err != nil {
		// Supported repositories are those present as keys in RuleMap.
		// see rules.go.
		if rev != "" && RuleMap[repo] != nil {
			c.LastKnownCommit = rev
			err = datastore.Put(ctx, ck, c)
			if err != nil {
				http.Error(resp, err.Error(), 500)
				return
			}

		} else {
			if rev == "" {
				http.Error(resp, "Missing starting_revision for new repo", 500)
			} else {

				http.Error(resp, "Invalid repository", 404)
			}
			return
		}
	}

	logResp, err := commitlog.LogFrom(ctx, repo, c.LastKnownCommit)
	if err != nil {
		http.Error(resp, err.Error(), 500)
		return
	}
	// Defer persisting c.LastKnownCommit and c.LastRelevantCommit in case
	// ScheduleAudit panics.
	defer func() {
		datastore.Put(ctx, ck, c)
	}()
	for _, commit := range logResp.Log {
		c.LastKnownCommit = commit.CommitHash
		accounts := [2]string{commit.Author.Email, commit.Committer.Email}
		for _, account := range accounts {
			if rules := RuleMap[repo][account]; rules != nil {
				if c.LastRelevantCommit != commit.CommitHash {
					rc := new(RelevantCommit)
					rc.CommitHash = commit.CommitHash
					rc.PreviousRelevantCommit = c.LastRelevantCommit
					rc.Status = auditScheduled
					// TODO(robertocn): Consider making the
					// repo/branch url part of the key.
					rck := datastore.NewKey(ctx, "RelevantCommit", rc.CommitHash, 0, nil)
					if err = datastore.Put(ctx, rck, rc); err != nil {
						http.Error(resp, err.Error(), 500)
						return
					}
					c.LastRelevantCommit = rc.CommitHash
				}
				serialCommit, err := json.Marshal(commit)
				if err != nil {
					http.Error(resp, err.Error(), 500)
					return
				}
				scheduleAudit(ctx, string(serialCommit), QueueNames[repo])
			}
		}
	}

}

// scheduleAudit schedules a new task to run the rules on the specified queue.
func scheduleAudit(ctx context.Context, serializedCommit string, q string) {
	t := taskqueue.NewPOSTTask("/_async/commitauditor", url.Values{
		"commit": {serializedCommit},
	})
	taskqueue.Add(ctx, q, t)
}
