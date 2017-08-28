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
)

const (
	// MaxAutoCommitsPerDay indicates how many commits may be landed by the
	// findit service account in any 24 hour period.
	MaxAutoCommitsPerDay = 4
)

// countRelevantCommits follows the relevant commits previous pointer until a
// commit older than the cutoff time is found, and counts those that match the
// account and action given as parameters.
//
// Panics upon datastore error.
func countRelevantCommits(ctx context.Context, rc *RelevantCommit, cutoff time.Time, account string, action string) int {
	counter := 0
	current := rc
loop:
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

		switch {
		case current.CommitTime.Before(cutoff):
			break loop
		case action == "Committed":
			if current.CommitterAccount == account {
				counter++
			}
		case action == "Authored":
			if current.AuthorAccount == account {
				counter++
			}
		}

	}
	return counter
}

func countCommittedBy(ctx context.Context, rc *RelevantCommit, cutoff time.Time, account string) int {
	return countRelevantCommits(ctx, rc, cutoff, account, "Committed")
}

// AutoCommitsPerDay verifies that at most MaxAutoCommitsPerDay commits in the
// 24 hours preceding the triggering commit were committed by the triggering
// account sent as parameter triggeringAccount.
func AutoCommitsPerDay(ctx context.Context, rc *RelevantCommit, triggeringAccount string) *RuleResult {
	result := &RuleResult{}
	result.RuleName = "AutoCommitsPerDay"
	result.RuleResultStatus = rulePassed
	cutoff := rc.CommitTime.Add(time.Duration(-24) * time.Hour)
	autoCommits := countCommittedBy(ctx, rc, cutoff, triggeringAccount)
	if autoCommits > MaxAutoCommitsPerDay {
		result.RuleResultStatus = ruleFailed
		result.Message = fmt.Sprintf(
			"More than %d commits were committed by %s account in 24 hours", MaxAutoCommitsPerDay, triggeringAccount)
	}
	return result
}
