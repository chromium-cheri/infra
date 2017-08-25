// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"fmt"
	"time"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/api/gitiles"
)

const (
	// MaxAutoCommitsPerDay indicates how many commits may be landed by the
	// findit service account in any 24 hour period.
	MaxAutoCommitsPerDay = 4
)

// RuleMap maps each monitored repository to a list of account/rule structs.
var RuleMap = map[string][]Rule{
	"https://chromium.googlesource.com/chrmium/src.git/+/master": {
		Rule{
			Account: "findit-for-me@appspot.gserviceaccount.com",
			Func:    AutoCommitsPerDay,
		},
	},
}

// Rule associates an account name with the rule function.
type Rule struct {
	Account string
	Func    RuleFunc
}

// RuleFunc is the function type for audit rules.
//
// They are expected to accept a context, a gitiles.Commit, its corresponding
// datastore entity, which is needed because it links to previous relevant
// commits, and finally, a triggering account..
//
// Rules are expected to panic if they cannot determine whether a policy has
// been broken or not.
//
// Rules should return a reference to a RuleResult
type RuleFunc func(context.Context, *gitiles.Commit, *RelevantCommit, string) *RuleResult

// Run calls the appropriate function and passes the triggering account.
func (r Rule) Run(ctx context.Context, c *gitiles.Commit, rc *RelevantCommit) *RuleResult {
	return r.Func(ctx, c, rc, r.Account)
}

// getRecentRelevantCommits follows the relevant commits previous pointer until
// a commit older than the cutoff time is found, and returns them in a slice.
// excluding the initial RelevantCommit given as parameter rc.
//
// Panics upondatastore error.
func getRecentRelevantCommits(ctx context.Context, rc *RelevantCommit, cutoff time.Time) []*RelevantCommit {
	recent := []*RelevantCommit{}
	current := rc
	for {
		if current.PreviousRelevantCommit == "" {
			break
		}

		current = &RelevantCommit{
			CommitHash:    current.PreviousRelevantCommit,
			ForRepoConfig: rc.ForRepoConfig,
		}
		err := ds.Get(ctx, current)
		if err != nil {
			panic(fmt.Sprintf("Could not retrieve relevant commit with hash %s", current.CommitHash))
		}

		if current.CommitTime.After(cutoff) {
			recent = append(recent, current)
		} else {
			break
		}

	}
	return recent
}

// AutoCommitsPerDay verifies that at most MaxAutoCommitsPerDay commits in the 24 hours preceding
// the triggering commit were committed by the triggering account sent as
// parameter ta.
func AutoCommitsPerDay(ctx context.Context, c *gitiles.Commit, rc *RelevantCommit, ta string) *RuleResult {
	result := &RuleResult{}
	result.RuleName = "AutoCommitsPerDay"
	result.RuleResultStatus = rulePassed
	g, err := getGitilesClient(ctx)
	if err != nil {
		panic(err)
	}

	autoCommits := 0
	if c.Committer.Email == ta {
		autoCommits++
	}
	cutoff := rc.CommitTime.Add(time.Duration(-24) * time.Hour)
	rcs := getRecentRelevantCommits(ctx, rc, cutoff)
	for _, currentRC := range rcs {
		c, err := currentRC.FromGitiles(ctx, g)
		if err != nil {
			panic(err)
		}
		if c.Committer.Email == ta {
			autoCommits++
		}
		if autoCommits > MaxAutoCommitsPerDay {
			result.RuleResultStatus = ruleFailed
			result.Message = fmt.Sprintf(
				"More than %d commits were committed by %s account in 24 hours", MaxAutoCommitsPerDay, ta)
			break
		}

	}
	return result
}
