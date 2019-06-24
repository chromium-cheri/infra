// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"time"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/api/gerrit"
)

const (
	// Do not ask gerrit about a change more than once every hour.
	pollInterval = time.Hour
	// Fail the audit if the reviewer does not +1 the commit within 7 days.
	gracePeriod = time.Hour * 24 * 7
)

// ChangeReviewed is a RuleFunc that verifies that someone other than the
// committer has reviewed the change.
type ChangeReviewed struct{}

// GetName returns the name of the rule.
func (rule ChangeReviewed) GetName() string {
	return "ChangeReviewed"
}

// Run executes the rule.
func (rule ChangeReviewed) Run(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	result := &RuleResult{}
	result.RuleName = rule.GetName()
	prevResult := PreviousResult(ctx, rc, result.RuleName)
	if prevResult != nil && (prevResult.RuleResultStatus != rulePending ||
		// If we checked gerrit recently, wait before checking again, leave the rule as pending.
		rc.LastExternalPoll.After(time.Now().Add(-pollInterval))) {
		return prevResult
	}
	rc.LastExternalPoll = time.Now()
	change := getChangeWithLabelDetails(ctx, ap, rc, cs)
	approvers := []string{}
	committers := []string{}
	for label, info := range change.Labels {
		for _, vote := range info.All {
			if vote.Value > 0 {
				if label == "Code-Review" {
					approvers = append(approvers, vote.Email)
				} else if label == "Commit-Queue" && vote.Value == 2 {
					committers = append(committers, vote.Email)
				}
			}
		}
	}
	deadline := rc.CommitTime.Add(gracePeriod)
	if len(approvers) > 1 || approvers[0] != committers[0] {
		result.RuleResultStatus = rulePassed
	} else if deadline.After(time.Now()) {
		result.RuleResultStatus = rulePending
	} else {

		result.RuleResultStatus = ruleFailed
		result.Message = fmt.Sprintf(
			"The commit was not approved by a reviewer other than the committer before %d days after landing.",
			int64(gracePeriod.Hours()/24))
	}
	return result
}

func getChangeWithLabelDetails(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *gerrit.Change {
	cls, _, err := cs.gerrit.ChangeQuery(ctx, gerrit.ChangeQueryParams{
		Query:   fmt.Sprintf("commit:%s", rc.CommitHash),
		Options: []string{"DETAILED_LABELS"},
	})
	if err != nil {
		panic(err)
	}
	if len(cls) == 0 {
		panic(fmt.Sprintf("no CL found for commit %q", rc.CommitHash))
	}
	return cls[0]
}
