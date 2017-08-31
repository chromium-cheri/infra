// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"golang.org/x/net/context"

	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/common/api/gitiles"
)

// RuleMap maps each monitored repository to a list of account/rules structs.
var RuleMap = map[string][]RuleSet{
	"chromium-src-master": {
		AccountRules{
			Account: "findit-for-me@appspot.gserviceaccount.com",
			Funcs:   []RuleFunc{DummyRule},
		},
	},
}

// RuleSet is a group of rules that can be decided to apply or not to a
// specific commit, as a unit.
type RuleSet interface {
	MatchesCommit(gitiles.Commit) bool
	MatchesRelevantCommit(*RelevantCommit) bool
}

// AccountRules is a RuleSet that applies to a commit if the commit has a given
// account as either its author or its committer.
type AccountRules struct {
	Account string
	Funcs   []RuleFunc
}

// MatchesCommit determines whether the AccountRules set it's bound to applies
// to the given commit.
func (ar AccountRules) MatchesCommit(c gitiles.Commit) bool {
	if c.Committer.Email == ar.Account || c.Author.Email == ar.Account {
		return true
	}
	return false
}

// MatchesRelevantCommit determines whether the AccountRules set it's bound to
// applies to the given commit entity.
func (ar AccountRules) MatchesRelevantCommit(c *RelevantCommit) bool {
	if c.CommitterAccount == ar.Account || c.AuthorAccount == ar.Account {
		return true
	}
	return false
}

// AuditParams exposes object shared by all rules (and the worker threads they
// are run on).
type AuditParams struct {
	TriggeringAccount string
	GitilesClient     *gitiles.Client
	GerritClient      *gerrit.Client
	RepoCfg           *RepoConfig
}

// RuleFunc is the function type for audit rules.
//
// They are expected to accept a context, an AuditParams and the datastore
// entity to be audited.
//
// Rules are expected to panic if they cannot determine whether a policy has
// been broken or not.
//
// Rules should return a reference to a RuleResult
type RuleFunc func(context.Context, *AuditParams, *RelevantCommit) *RuleResult

// DummyRule is useless, only meant as a placeholder.
//
// Rules are expected to accept a Commit and return a
// reference to a RuleResult
func DummyRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit) *RuleResult {
	result := &RuleResult{}
	result.RuleName = "dummy_rule_name"
	if rc.CommitHash != "deadbeef" {
		result.RuleResultStatus = rulePassed
	} else {
		result.RuleResultStatus = ruleFailed
		result.Message = "DummyProperty or the commit hash was deadbeef"
	}
	return result
}
