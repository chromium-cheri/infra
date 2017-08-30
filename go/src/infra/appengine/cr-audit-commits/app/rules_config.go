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
var RuleMap = map[string][]AccountRules{
	"chromium-src-master": {
		AccountRules{
			Account: "findit-for-me@appspot.gserviceaccount.com",
			Funcs:   []RuleFunc{DummyRule},
		},
	},
}

// AccountRules associates an account name with a list of rule functions.
type AccountRules struct {
	Account string
	Funcs   []RuleFunc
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
