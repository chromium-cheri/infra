// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"
)

// AuditStatus is the enum for RelevantCommit.Status.
type AuditStatus int

const (
	auditScheduled AuditStatus = iota
	auditCompleted
	auditCompletedWithViolation
	auditFailed
)

// ToString returns a human-readable version of this status.
func (as AuditStatus) ToString() string {
	switch as {
	case auditScheduled:
		return "Audit Scheduled"
	case auditCompleted:
		return "Audited OK"
	case auditCompletedWithViolation:
		return "Violation Found"
	case auditFailed:
		return "Audit Failed"
	default:
		return fmt.Sprintf("Unknown status: %d", int(as))
	}
}

// ColorCode returns a stirng used to color code the string, as a css class for
// example.
func (as AuditStatus) ColorCode() string {
	switch as {
	case auditCompleted:
		return "green-status"
	case auditCompletedWithViolation:
		return "red-status"
	case auditFailed:
		return "red-status"
	default:
		return "normal-status"
	}
}

// ToShortString returns a short string version of this status meant to be used
// as datapoint labels for metrics.
func (as AuditStatus) ToShortString() string {
	switch as {
	case auditCompleted:
		return "passed"
	case auditCompletedWithViolation:
		return "violation"
	case auditFailed:
		return "failed"
	case auditScheduled:
		return "pending"
	default:
		return fmt.Sprintf("unknown:%d", int(as))
	}
}

// RuleStatus is the enum for RuleResult.RuleResultStatus.
type RuleStatus int

const (
	ruleFailed RuleStatus = iota
	rulePassed
	ruleSkipped
)

// ToString returns a human-readable version of this status.
func (rs RuleStatus) ToString() string {
	switch rs {
	case ruleFailed:
		return "Rule Failed"
	case rulePassed:
		return "Rule Passed"
	case ruleSkipped:
		return "Rule Skipped"
	default:
		return fmt.Sprintf("Unknown status: %d", int(rs))
	}
}

// ColorCode returns a stirng used to color code the string, as a css class for
// example.
func (rs RuleStatus) ColorCode() string {
	switch rs {
	case ruleFailed:
		return "red-status"
	case rulePassed:
		return "green-status"
	default:
		return "normal-status"
	}
}

// RepoState contains the state for each repository we audit.
type RepoState struct {
	// RepoURL is expected to point to a branch e.g.
	// https://chromium.googlesource.com/chromium/src.git/+/master
	RepoURL string `gae:"$id"`

	LastKnownCommit        string
	LastKnownCommitTime    time.Time
	LastRelevantCommit     string
	LastRelevantCommitTime time.Time
}

// RelevantCommit points to a node in a linked list of commits that have
// been considered relevant by CommitScanner.
type RelevantCommit struct {
	RepoStateKey *ds.Key `gae:"$parent"`
	CommitHash   string  `gae:"$id"`

	PreviousRelevantCommit string
	Status                 AuditStatus
	Result                 []RuleResult
	CommitTime             time.Time
	CommitterAccount       string
	AuthorAccount          string
	CommitMessage          string `gae:",noindex"`
	Retries                int32

	// This will catch deprecated fields such as IssueID
	LegacyFields ds.PropertyMap `gae:",extra"`

	// NotifiedAll will be true if all applicable notifications have been
	// processed.
	NotifiedAll bool

	// NotificationStates will have strings of the form `key:value` where
	// the key identifies a specific ruleset that might apply to this
	// commit and value is a freeform string that makes sense to the
	// notification function, used to keep track of the state between
	// retries. e.g. To avoid sending duplicate emails if the notification
	// sends multiple emails and only partially succeeds on the first
	// attempt.
	NotificationStates []string
}

// RuleResult represents the result of applying a single rule to a commit.
type RuleResult struct {
	RuleName         string
	RuleResultStatus RuleStatus
	Message          string
	// Freeform string that can be used by rules to pass data to notifiers.
	// Notably used by the .GetToken and .SetToken methods.
	MetaData string `gae:",noindex"`
}

// GetToken returns the value of a token, and a boolean indicating if the token
// exists (as opposed to the token being the empty string).
// Assumes rr.MetaData is a \n separated list of "key:value" strings, used by
// rules to specify details of the notification not conveyed in the .Message
// field.
func (rr *RuleResult) GetToken(ctx context.Context, tokenName string) (string, bool) {
	tokenName = escapeToken(tokenName)
	pairs := strings.Split(rr.MetaData, "\n")
	for _, v := range pairs {
		parts := strings.SplitN(v, ":", 2)
		if len(parts) != 2 {
			logging.Warningf(ctx, "Missing ':' separator in key:value token %s in RuleResult.MetaData", v)
			continue
		}
		if parts[0] != tokenName {
			continue
		}
		return unescapeToken(parts[1]), true
	}
	return "", false
}

// SetToken modifies the value of the token if it exists, or adds it if not.
// Assumes rr.MetaData is a \n separated list of "key:value" strings, used by
// rules to specify details of the notification not conveyed in the .Message
// field.
func (rr *RuleResult) SetToken(ctx context.Context, tokenName string, tokenValue string) error {
	var err error
	tokenValue = escapeToken(tokenValue)
	tokenName = escapeToken(tokenName)
	if strings.Index(tokenValue, "\n") != -1 || strings.Index(tokenName, "\n") != -1 {
		err = fmt.Errorf("No newlines are allowed on token names or values")
	}
	if err == nil && strings.Index(tokenName, ":") != -1 {
		err = fmt.Errorf("No colons are allowed on token names")
	}
	if err != nil {
		logging.WithError(err).Warningf(ctx, "Attempted to set '%s' to '%s', and one of those is invalid")
		return err
	}
	modified := false
	newVal := fmt.Sprintf("%s:%s", tokenName, tokenValue)
	pairs := strings.Split(rr.MetaData, "\n")
	for i, v := range pairs {
		if strings.HasPrefix(v, tokenName+":") {
			pairs[i] = newVal
			modified = true
			break
		}
	}
	if !modified {
		pairs = append(pairs, newVal)
	}
	rr.MetaData = strings.Join(pairs, "\n")
	return nil
}

// GetViolations returns the subset of RuleResults that are violations.
func (rc *RelevantCommit) GetViolations() []RuleResult {
	violations := []RuleResult{}
	for _, rr := range rc.Result {
		if rr.RuleResultStatus == ruleFailed {
			violations = append(violations, rr)
		}
	}
	return violations
}

// SetNotificationState stores the state for a given rule set.
func (rc *RelevantCommit) SetNotificationState(ruleSetName string, state string) {
	prefix := fmt.Sprintf("%s:", ruleSetName)
	fullTag := fmt.Sprintf("%s:%s", ruleSetName, state)
	for i, v := range rc.NotificationStates {
		if strings.HasPrefix(v, prefix) {
			rc.NotificationStates[i] = fullTag
			return
		}
	}
	rc.NotificationStates = append(rc.NotificationStates, fullTag)
}

// GetNotificationState retrieves the state for a rule set from the
// NotificationStates field.
func (rc *RelevantCommit) GetNotificationState(ruleSetName string) string {
	prefix := fmt.Sprintf("%s:", ruleSetName)
	for _, v := range rc.NotificationStates {
		if strings.HasPrefix(v, prefix) {
			return strings.TrimPrefix(v, prefix)
		}
	}
	return ""
}
