// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"fmt"
	"strings"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/api/gitiles"
	gitilespb "go.chromium.org/luci/common/proto/gitiles"
)

const (
	TYPE_DIR  = "dir"
	TYPE_FILE = "file"
)

// OnlyModifiesVersionFile is a RuleFunc that verifies that the only filed
// modified by the audited CL is ``chrome/VERSION``.
func OnlyModifiesVersionFile(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients) *RuleResult {
	return onlyModifiesFileRule(ctx, ap, rc, cs, "OnlyModifiesVersionFile", "chrome/VERSION")
}

// onlyModifiesFileRule is a shared implementation for RuleFuncs which verify
// that only one file is modified by the audited CL.
func onlyModifiesFileRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, ruleName, file string) *RuleResult {
	return onlyModifiesPathsRule(ctx, ap, rc, cs, ruleName, []*path{
		&path{
			Name: file,
			Type: TYPE_FILE,
		},
	})
}

// onlyModifiesDirRule is a shared implementation for RuleFuncs which verify
// that only files within the given directory are modified by the audited CL.
func onlyModifiesDirRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, ruleName, dir string) *RuleResult {
	return onlyModifiesPathsRule(ctx, ap, rc, cs, ruleName, []*path{
		&path{
			Name: dir,
			Type: TYPE_DIR,
		},
	})
}

// path is a struct describing a file or directory within the git repo.
type path struct {
	Name string
	Type string
}

// onlyModifiesPathsRule is a shared implementation for RuleFuncs which verify
// that only the given path(s) are modified by the audited CL.
func onlyModifiesPathsRule(ctx context.Context, ap *AuditParams, rc *RelevantCommit, cs *Clients, ruleName string, paths []*path) *RuleResult {
	// Find the diff.
	host, project, err := gitiles.ParseRepoURL(ap.RepoCfg.BaseRepoURL)
	if err != nil {
		panic(err)
	}
	gc, err := cs.NewGitilesClient(host)
	if err != nil {
		panic(err)
	}
	resp, err := gc.Log(ctx, &gitilespb.LogRequest{
		Project:  project,
		Treeish:  rc.CommitHash,
		PageSize: 1,
		TreeDiff: true,
	})
	if err != nil {
		panic(err)
	}
	if len(resp.Log) != 1 {
		panic(fmt.Sprintf("Could not find commit %s through gitiles", rc.CommitHash))
	}
	td := resp.Log[0].TreeDiff

	// Verify that the CL only modifies the given paths.
	dirs := make([]string, 0, len(paths))
	files := make(map[string]bool, len(paths))
	for _, p := range paths {
		if p.Type == TYPE_DIR {
			dirs = append(dirs, p.Name)
		} else if p.Type == TYPE_FILE {
			files[p.Name] = true
		}
	}
	check := func(path string) bool {
		if files[path] {
			return true
		}
		for _, dir := range dirs {
			if strings.HasPrefix(path, dir) {
				return true
			}
		}
		return false
	}
	ok := true
	for _, path := range td {
		if !check(path.OldPath) {
			ok = false
			break
		}
		if !check(path.NewPath) {
			ok = false
			break
		}
	}

	// Report results.
	result := &RuleResult{
		RuleName:         ruleName,
		RuleResultStatus: ruleFailed,
	}
	if ok {
		result.RuleResultStatus = rulePassed
	} else {
		allowedPathsStr := ""
		if len(paths) > 0 {
			allowedPathsStr = paths[0].Name
			for _, p := range paths[1:] {
				allowedPathsStr += ", " + p.Name
			}
		}
		result.Message = fmt.Sprintf("The automated account %s was expected to only modify one of [%s] on the automated commit %s"+
			" but it seems to have modified other files.", ap.TriggeringAccount, allowedPathsStr, rc.CommitHash)
	}
	return result
}
