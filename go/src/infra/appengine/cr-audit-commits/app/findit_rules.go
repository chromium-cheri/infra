// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"fmt"
	"strconv"
	"time"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/api/gerrit"
)

const (
	// MaxAutoCommitsPerDay indicates how many commits may be landed by the
	// findit service account in any 24 hour period.
	MaxAutoCommitsPerDay = 4
	// MaxAutoRevertsPerDay indicates how many reverts may be created by the
	// findit service account in any 24 hour period.
	MaxAutoRevertsPerDay = 10
	// MaxCulpritAge indicates the maximum delay allowed between a culprit
	// and findit reverting it.
	MaxCulpritAge = 24 * time.Hour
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

func countAuthoredBy(ctx context.Context, rc *RelevantCommit, cutoff time.Time, account string) int {
	return countRelevantCommits(ctx, rc, cutoff, account, "Authored")
}

// AutoCommitsPerDay verifies that at most MaxAutoCommitsPerDay commits in the
// 24 hours preceding the triggering commit were committed by the triggering
// account.
func AutoCommitsPerDay(ctx context.Context, ap *AuditParams, rc *RelevantCommit) *RuleResult {
	result := &RuleResult{}
	result.RuleName = "AutoCommitsPerDay"
	result.RuleResultStatus = rulePassed
	cutoff := rc.CommitTime.Add(time.Duration(-24) * time.Hour)
	autoCommits := countCommittedBy(ctx, rc, cutoff, ap.TriggeringAccount)
	if autoCommits > MaxAutoCommitsPerDay {
		result.RuleResultStatus = ruleFailed
		result.Message = fmt.Sprintf(
			"More than %d commits were committed by %s account in 24 hours", MaxAutoCommitsPerDay, ap.TriggeringAccount)
	}
	return result
}

// AutoRevertsPerDay verifies that at most MaxAutoRevertsPerDay commits in the
// 24 hours preceding the triggering commit were committed by the triggering
// account.
func AutoRevertsPerDay(ctx context.Context, ap *AuditParams, rc *RelevantCommit) *RuleResult {
	result := &RuleResult{}
	result.RuleName = "AutoRevertsPerDay"
	result.RuleResultStatus = rulePassed
	cutoff := rc.CommitTime.Add(time.Duration(-24) * time.Hour)
	autoReverts := countAuthoredBy(ctx, rc, cutoff, ap.TriggeringAccount)
	if autoReverts > MaxAutoRevertsPerDay {
		result.RuleResultStatus = ruleFailed
		result.Message = fmt.Sprintf(
			"More than %d commits were created by %s account in 24 hours", MaxAutoRevertsPerDay, ap.TriggeringAccount)
	}
	return result
}

// CulpritAge verifies that the culprit being reverted is less than 24 hours
// older than the revert.
func CulpritAge(ctx context.Context, ap *AuditParams, rc *RelevantCommit) *RuleResult {
	result := &RuleResult{}
	result.RuleName = "CulpritAge"
	result.RuleResultStatus = rulePassed
	cls, _, err := ap.GerritClient.Query(ctx, gerrit.QueryRequest{Query: rc.CommitHash})
	if err != nil {
		panic(err)
	}
	d, err := ap.GerritClient.GetDetails(ctx, cls[0].ChangeID, []string{})
	if err != nil {
		panic(err)
	}
	if d.RevertOf == 0 {
		panic(fmt.Sprintf("Could not get revert_of property for revert %q", rc.CommitHash))
	}
	culprit, err := ap.GerritClient.GetDetails(ctx, strconv.Itoa(d.RevertOf), []string{"CURRENT_REVISION"})
	if err != nil {
		panic(err)
	}
	if culprit.CurrentRevision == "" {
		panic(fmt.Sprintf("Could not get current_revision property for cl %q", culprit.ChangeNumber))
	}
	c, err := ap.GitilesClient.Log(ctx, ap.RepoCfg.BaseRepoURL, culprit.CurrentRevision, 1)
	if err != nil {
		panic(err)
	}
	commitTime, err := c[0].Committer.GetTime()
	if err != nil {
		panic(err)
	}
	if rc.CommitTime.Sub(commitTime) > MaxCulpritAge {
		result.RuleResultStatus = ruleFailed
		result.Message = fmt.Sprintf("The revert %s landed more than %s after the culprit %s landed",
			rc.CommitHash, MaxCulpritAge, c[0].Commit)

	}
	return result
}
