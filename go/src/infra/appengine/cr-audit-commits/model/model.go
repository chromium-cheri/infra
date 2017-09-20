// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package model contains types used in cr-audit-commits.appspot.com.
package model

import (
	"fmt"
	"time"

	ds "go.chromium.org/gae/service/datastore"
)

// AuditStatus is the enum for RelevantCommit.Status.
type AuditStatus int

// These represent the possible statuses a relevant commit can be in.
const (
	AuditScheduled AuditStatus = iota
	AuditCompleted
	AuditCompletedWithViolation
)

// ToString returns a human-readable version of this status.
func (as AuditStatus) ToString() string {
	switch as {
	case AuditScheduled:
		return "Audit Scheduled"
	case AuditCompleted:
		return "Audited OK"
	case AuditCompletedWithViolation:
		return "Violation Found"
	default:
		return fmt.Sprintf("Unknown status: %d", int(as))
	}
}

// RuleStatus is the enum for RuleResult.RuleResultStatus.
type RuleStatus int

// These are the possible results for executing a rule on a commit.
const (
	RuleFailed RuleStatus = iota
	RulePassed
	RuleSkipped
)

// ToString returns a human-readable version of this status.
func (rs RuleStatus) ToString() string {
	switch rs {
	case RuleFailed:
		return "Rule Failed"
	case RulePassed:
		return "Rule Passed"
	case RuleSkipped:
		return "Rule Skipped"
	default:
		return fmt.Sprintf("Unknown status: %d", int(rs))
	}
}

// RepoState contains the state for each repository we audit.
type RepoState struct {
	// RepoURL is expected to point to a branch e.g.
	// https://chromium.googlesource.com/chromium/src.git/+/master
	RepoURL string `gae:"$id"`

	LastKnownCommit    string
	LastRelevantCommit string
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
	CommitMessage          string
	IssueID                int32
}

// RuleResult represents the result of applying a single rule to a commit.
type RuleResult struct {
	RuleName         string
	RuleResultStatus RuleStatus
	Message          string
}
