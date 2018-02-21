// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"time"

	ds "go.chromium.org/gae/service/datastore"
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
	IssueID                int32
	Retries                int32
	NotificationComponents []string

	// NotifiedAll will be true if all applicable notifications have been
	// processed.
	NotifiedAll bool

	// NotificationsSent will have a string for each applicable kind of
	// notification that has been processed to avoid resending one type of
	// notification when another fails and the whole set is retried. This is
	// meant to be used through the helper methods below.
	NotificationsSent []string
}

// RuleResult represents the result of applying a single rule to a commit.
type RuleResult struct {
	RuleName         string
	RuleResultStatus RuleStatus
	Message          string
}

// SetNotificationSent marks a given kind of notification as sent, or not sent.
func (rc *RelevantCommit) SetNotificationSent(notificationType string, sent bool) {
	if sent {
		for _, v := range rc.NotificationsSent {
			if v == notificationType {
				return
			}
		}
		rc.NotificationsSent = append(rc.NotificationsSent, notificationType)
	} else {
		for i, v := range rc.NotificationsSent {
			if v == notificationType {
				rc.NotificationsSent = append(rc.NotificationsSent[:i], rc.NotificationsSent[i+1:]...)
				return
			}
		}
	}
}

// GetNotificationSent checks the NotificationsSent field to see if a given
// type of notification has already been sent.
func (rc *RelevantCommit) GetNotificationSent(notificationType string) bool {
	for _, v := range rc.NotificationsSent {
		if v == notificationType {
			return true
		}
	}
	return false
}
