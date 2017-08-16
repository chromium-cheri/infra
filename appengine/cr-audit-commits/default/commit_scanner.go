// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"appengine"
	"appengine/datastore"
	"appengine/taskqueue"

	"commitlog"
)

// commitScanner is a handler function that gets the list of new commits and
// if they are relevant, records details about them and schedules detailed
// audits.
//
// It expects the 'repo' parameter containing a url to a valid gitiles-enabled
// git repository and branch.
// e.g. "https://chromium.googlesource.com/infra/infra/+/master"
//
// The handler uses this url as a key to retrieve the state of the last run
// from the datastore and resume the git log from the last known commit.
//
// Returns 200 http status if no errors occur.
func commitScanner(w http.ResponseWriter, req *http.Request) {
	//TODO(robertocn): Make sure the user is admin.
	repo := req.FormValue("repo")
	ctx := appengine.NewContext(req)
	c := new(RepoConfig)
	ck := datastore.NewKey(ctx, "RepoConfig", repo, 0, nil)
	if err := datastore.Get(ctx, ck, c); err != nil {
		if rev := req.FormValue("starting_revision"); rev != "" && commitlog.ValidRepo(repo) {
			c.LastKnownCommit = rev
			_, err = datastore.Put(ctx, ck, c)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}

		} else {
			if rev == "" {
				http.Error(w, "Missing starting_revision for new repo", 500)
			} else {

				http.Error(w, "Invalid repository", 404)
			}
			return
		}
	}

	logResp, err := commitlog.LogFrom(ctx, repo, c.LastKnownCommit)
	if err != nil {
		http.Error(w, err.Error(), 500)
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
			if rules := RuleMap[account]; len(rules) != 0 {
				if c.LastRelevantCommit != commit.CommitHash {
					rc := new(RelevantCommit)
					rc.CommitHash = commit.CommitHash
					rc.PreviousRelevantCommit = c.LastRelevantCommit
					rc.Status = auditScheduled
					// TODO(robertocn): Consider making the
					// repo/branch url part of the key.
					rck := datastore.NewKey(ctx, "RelevantCommit", rc.CommitHash, 0, nil)
					if _, err = datastore.Put(ctx, rck, rc); err != nil {
						http.Error(w, err.Error(), 500)
						return
					}
					c.LastRelevantCommit = rc.CommitHash
				}
				serialCommit, err := json.Marshal(commit)
				if err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				scheduleAudit(ctx, string(serialCommit), rules, QueueNames[repo])
			}
		}
	}

}

// scheduleAudit schedules a new task to run the rules on the specified queue.
func scheduleAudit(ctx appengine.Context, serializedCommit string, rules []string, q string) {
	r := strings.Join(rules, ",")
	t := taskqueue.NewPOSTTask("/commit_auditor", url.Values{
		"commit": {serializedCommit},
		"rules":  {r},
	})
	taskqueue.Add(ctx, t, q)
}
