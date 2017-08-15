// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"time"
)

// RelevantCommit.Status
const (
	auditScheduled = iota
	auditComplete  = iota
)

// RuleResult.RuleResultStatus
const (
	rulePassed  = iota
	ruleFailed  = iota
	ruleSkipped = iota
)

// RuleMapping maps a committer email to a list of rule names.
type RuleMapping map[string][]string

// RepoConfg contains the configuration and state for each repository we audit.
type RepoConfig struct {
	LastKnownCommit    string
	LastRelevantCommit string
	QueueName          string
	Rules              RuleMapping
}

// TODO(robertocn): This type should contain a datastore key of
//	CommitAuditResult instead of an instance of it.
//	We should be able to persist them separately.

// RelevantCommit points to a node in a linked list of commits that have
// been considered relevant by CommitScanner.
type RelevantCommit struct {
	CommitHash             string
	PreviousRelevantCommit string
	Status                 uint8
	Result                 CommitAuditResult
}

// CommitAuditResult represents the results of auditing one commit.
type CommitAuditResult struct {
	RuleResults         []RuleResult
	TriggeringTimestamp time.Time
	TriggeringCommit    string
}

// RuleResult represents the result of applying a single rule to a commit.
type RuleResult struct {
	RuleName         string
	RuleResultStatus uint8
	Message          string
	OffendingCommits []string
}
