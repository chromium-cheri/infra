// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"golang.org/x/net/context"
)

// AutoRollRulesAFDOVersion returns an AccountRules instance for an account
// which should only modify ``chrome/android/profiles/newest.txt``.
func AutoRollRulesAFDOVersion(account string) AccountRules {
	return AccountRules{
		Account: account,
		Funcs: []RuleFunc{
			OnlyModifiesAFDOVersion,
		},
		notificationFunction: fileBugForAutoRollViolation,
	}
}

// AutoRollRulesDEPS returns an AccountRules instance for an account which should
// only modify the ``DEPS`` file.
func AutoRollRulesDEPS(account string) AccountRules {
	return AccountRules{
		Account: account,
		Funcs: []RuleFunc{
			OnlyModifiesDEPSFile,
		},
		notificationFunction: fileBugForAutoRollViolation,
	}
}

// AutoRollRulesFuchsiaSDKVersion returns an AccountRules instance for an
// account which should only modifiy ``build/fuchsia/sdk.sha1``.
func AutoRollRulesFuchsiaSDKVersion(account string) AccountRules {
	return AccountRules{
		Account: account,
		Funcs: []RuleFunc{
			OnlyModifiesFuchsiaSDKVersion,
		},
		notificationFunction: fileBugForAutoRollViolation,
	}
}

// AutoRollRulesSKCMS returns an AccountRules instance for an account which
// should only modify ``third_party/skcms``.
func AutoRollRulesSKCMS(account string) AccountRules {
	return AccountRules{
		Account: account,
		Funcs: []RuleFunc{
			OnlyModifiesSKCMS,
		},
		notificationFunction: fileBugForAutoRollViolation,
	}
}

// OnlyModifiesDEPSFile is a RuleFunc that verifies that the only file
// modified by the audited CL is ``DEPS``.
func OnlyModifiesDEPSFile(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	return onlyModifiesFileRule(ctx, ap, rc, cs, "OnlyModifiesDEPSFile", []*path{
		&path{
			Name: "DEPS",
			Type: TYPE_FILE,
		},
	})
}

// OnlyModifiesAFDOVersion is a RuleFunc which verifies that the only file
// modified by the audited CL is ``chrome/android/profiles/newest.txt``.
func OnlyModifiesAFDOVersion(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	return onlyModifiesFileRule(ctx, ap, rc, cs, "OnlyModifiesAFDOVersion", []*path{
		&path{
			Name: "chrome/android/profiles/newest.txt",
			Type: TYPE_FILE,
		},
	})
}

// OnlyModifiesFuchsiaSDKVersion is a RuleFunc which verifies that the only file
// modified by the audited CL is ``build/fuchsia/sdk.sha1``.
func OnlyModifiesFuchsiaSDKVersion(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	return onlyModifiesFileRule(ctx, ap, rc, cs, "OnlyModifiesFuchsiaSDKVersion", []*path{
		&path{
			Name: "build/fuchsia/sdk.sha1",
			Type: TYPE_FILE,
		},
	})
}

// OnlyModifiesSKCMS is a RuleFunc which verifies that the audited CL only
// modifies files in the ``third_party/skcms`` directory.
func OnlyModifiesSKCMS(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	return onlyModifiesDirRule(ctx, ap, rc, cs, "OnlyModifiesSKCMS", []*path{
		&path{
			Name: "third_party/skcms",
			Type: TYPE_DIR,
		},
	})
}
