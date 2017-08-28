// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"golang.org/x/net/context"
)

// RuleMap maps each monitored repository to a list of account/rules structs.
var RuleMap = map[string][]AccountRules{
	"https://chromium.googlesource.com/chrmium/src.git/+/master": {
		AccountRules{
			Account: "findit-for-me@appspot.gserviceaccount.com",
			Funcs:   []RuleFunc{AutoCommitsPerDay},
		},
	},
}

// AccountRules associates an account name with a list of rule functions.
type AccountRules struct {
	Account string
	Funcs   []RuleFunc
}

// RuleFunc is the function type for audit rules.
//
// They are expected to accept a context, its datastore entity and a triggering
// account.
//
// Rules are expected to panic if they cannot determine whether a policy has
// been broken or not.
//
// Rules should return a reference to a RuleResult
type RuleFunc func(context.Context, *RelevantCommit, string) *RuleResult
