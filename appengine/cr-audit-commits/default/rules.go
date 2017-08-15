// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"commitlog"
)

type RuleNameToFunc map[string](func(RuleContext, commitlog.Commit) *RuleResult)

var RuleNames *RuleNameToFunc

func init() {
	ruleNames := RuleNameToFunc{"dummy_rule_name": DummyRule}
	RuleNames = &ruleNames
}

// Meant to contain information other than the commit needed for rule execution.
// e.g. The url of the failed build, or the hash of the commit it reverts, etc.
type RuleContext struct {
	DummyProperty string
}

// DummyRule is useless, only meant as a placeholder.
func DummyRule(rc RuleContext, c commitlog.Commit) *RuleResult {
	result := new(RuleResult)
	result.RuleName = "dummy_rule_name"
	if rc.DummyProperty != "fail" && c.CommitHash != "deadbeef" {
		result.RuleResultStatus = rulePassed
	} else {
		result.RuleResultStatus = ruleFailed
		result.Message = "Either the RuleContext contained a failing DummyProperty or the commit hash was deadbeef"
		result.OffendingCommits = append(result.OffendingCommits, c.CommitHash)
	}
	return result
}
