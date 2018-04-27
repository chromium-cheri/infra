// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/proto/git"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
)

// OnlyModifiesVersionFile is a RuleFunc that verifies that the only filed
// modified by the audited CL is ``chrome/VERSION``.
func OnlyModifiesVersionFile(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	return onlyModifiesFileRule(ctx, ap, rc, cs, "OnlyModifiesVersionFile", "chrome/VERSION")
}

// onlyModifiesFile is a shared implementation for RuleFuncs which verify that
// only one file is modified by the audited CL.
func onlyModifiesFileRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, ruleName, file string) *RuleResult {
	return onlyModifiesPathRule(ctx, ap, rc, cs, ruleName, file, onlyModifiesFile)
}

// onlyModifiesDir is a shared implementation for RuleFuncs which verify that
// only files within the given directory are modified by the audited CL.
func onlyModifiesDirRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, ruleName, dir string) *RuleResult {
	return onlyModifiesPathRule(ctx, ap, rc, cs, ruleName, dir, onlyModifiesDir)
}

// onlyModifiesPathRule is a shared implementation for RuleFuncs which verify
// that only the given path(s) are modified by the audited CL.
func onlyModifiesPathRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, ruleName, pathName string, fn checkOnlyModifies) *RuleResult {
	result := &RuleResult{
		RuleName:         ruleName,
		RuleResultStatus: ruleFailed,
	}

	ok, err := fn(ctx, ap, rc, cs, pathName)
	if err != nil {
		panic(err)
	}
	if ok {
		result.RuleResultStatus = rulePassed
	} else {
		result.Message = fmt.Sprintf("The automated account %s was expected to only modify %s on the automated commit %s"+
			" but it seems to have modified other files.", ap.TriggeringAccount, pathName, rc.CommitHash)
	}
	return result
}

type checkOnlyModifies func(context.Context, *AuditParams, *RelevantCommit, *Clients, string) (bool, error)

func onlyModifiesFile(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, fn string) (bool, error) {
	host, project, err := gitiles.ParseRepoURL(ap.RepoCfg.BaseRepoURL)
	if err != nil {
		return false, err
	}
	gc, err := cs.NewGitilesClient(host)
	if err != nil {
		return false, err
	}
	resp, err := gc.Log(ctx, &gitilespb.LogRequest{
		Project:  project,
		Treeish:  rc.CommitHash,
		PageSize: 1,
		TreeDiff: true,
	})
	if err != nil {
		return false, err
	}
	if len(resp.Log) != 1 {
		return false, fmt.Errorf("Could not find commit %s through gitiles", rc.CommitHash)
	}
	td := resp.Log[0].TreeDiff
	return len(td) == 1 && td[0].Type == git.Commit_TreeDiff_MODIFY && td[0].OldPath == fn && td[0].NewPath == fn, nil
}

func onlyModifiesDir(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, dn string) (bool, error) {
	host, project, err := gitiles.ParseRepoURL(ap.RepoCfg.BaseRepoURL)
	if err != nil {
		return false, err
	}
	gc, err := cs.NewGitilesClient(host)
	if err != nil {
		return false, err
	}
	resp, err := gc.Log(ctx, &gitilespb.LogRequest{
		Project:  project,
		Treeish:  rc.CommitHash,
		PageSize: 1,
		TreeDiff: true,
	})
	if err != nil {
		return false, err
	}
	if len(resp.Log) != 1 {
		return false, fmt.Errorf("Could not find commit %s through gitiles", rc.CommitHash)
	}
	td := resp.Log[0].TreeDiff
	for _, f := range td {
		if !strings.HasPrefix(f.OldPath, dn) || !strings.HasPrefix(f.NewPath, dn) {
			return false, nil
		}
	}
	return true, nil
}
