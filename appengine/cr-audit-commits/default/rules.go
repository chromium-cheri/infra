// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"commitlog"
)

// RuleContext is meant to contain information other than the commit needed
// for rule execution.
//
// e.g. The url of the failed build, or the hash of the commit it reverts, etc.
type RuleContext struct {
	DummyProperty string
}

// RuleMapping maps a committer email to a list of rule names.
type RuleMapping map[string][]string

// RuleNameToFunc maps the name of a rule to the function that implements it.
type RuleNameToFunc map[string](func(RuleContext, commitlog.Commit) *RuleResult)

// Globals using the types above. Initialized in init() below.
// Add mappings to new rules here.
var RuleNames = RuleNameToFunc{"dummy_rule_name": DummyRule}

// Add mapping from accounts to rules here.
var RuleMap = RuleMapping{
	"https://chromium.googlesource.com/infra/infra/+/master": {
		"dummy_rule_name",
	},
}

// DummyRule is useless, only meant as a placeholder.
//
// Rules are expected to accept a RuleContext and a Commit and return a
// reference to a RuleResult
func DummyRule(rc RuleContext, c commitlog.Commit) *RuleResult {
	result := new(RuleResult)
	result.RuleName = "dummy_rule_name"
	if rc.DummyProperty != "fail" && c.CommitHash != "deadbeef" {
		result.RuleResultStatus = rulePassed
	} else {
		result.RuleResultStatus = ruleFailed
		result.Message = "Either the RuleContext contained a failing " +
			"DummyProperty or the commit hash was deadbeef"
	}
	return result
}
