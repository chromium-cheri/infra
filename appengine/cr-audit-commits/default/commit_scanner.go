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
	"time"

	"appengine"
	"appengine/datastore"
	"appengine/taskqueue"

	"commitlog"
)

func commitScanner(w http.ResponseWriter, req *http.Request) {
	//TODO(robertocn): Make sure the user is admin.
	repo := req.FormValue("repo")
	ctx := appengine.NewContext(req)
	c := new(RepoConfig)
	ck := datastore.NewKey(ctx, "RepoConfig", repo, 0, nil)
	if err := datastore.Get(ctx, ck, c); err != nil {
		http.Error(w, "Unknown repository", 404)
		defaultRepo(ctx)
		return
	}
	if c.LastKnownCommit == "" {
		if rev := req.FormValue("starting_revision"); rev != "" {
			c.LastKnownCommit = rev
			datastore.Put(ctx, ck, c)
		} else {
			http.Error(w, "Need a starting revision", 500)
			return
		}
	}

	commits, err := commitlog.LogFrom(repo, c.LastKnownCommit)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	// Defer persisting c.LastKnownCommit and c.LastRelevantCommit in case ScheduleAudit panics.
	defer func() {
		datastore.Put(ctx, ck, c)
	}()
	for _, commit := range commits {
		c.LastKnownCommit = commit.CommitHash
		accounts := [2]string{commit.AuthorEmail, commit.CommitterEmail}
		for _, account := range accounts {
			if rules := c.Rules[account]; len(rules) != 0 {
				if c.LastRelevantCommit != commit.CommitHash {
					rc := new(RelevantCommit)
					rc.CommitHash = commit.CommitHash
					rc.PreviousRelevantCommit = c.LastRelevantCommit
					rc.Status = auditScheduled
					rc.Result.TriggeringTimestamp = time.Now()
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
				scheduleAudit(ctx, string(serialCommit), rules, c.QueueName)
			}
		}
	}

}

// Creates a new task to run the rules on the specified queue
func scheduleAudit(ctx appengine.Context, serializedCommit string, rules []string, q string) {
	r := strings.Join(rules, ",")
	t := taskqueue.NewPOSTTask("/commit_auditor", url.Values{
		"commit": {serializedCommit},
		"rules":  {r},
	})
	taskqueue.Add(ctx, t, q)
}
