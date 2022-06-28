// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// package culpritverification verifies if a suspect is a culprit.
package culpritverification

import (
	"context"
	"infra/appengine/gofindit/internal/gitiles"
	gfim "infra/appengine/gofindit/model"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
)

func VerifyHeuristicAnalysisResult(c context.Context, heuristicAnalysis *gfim.CompileHeuristicAnalysis, failedBuildId int64) error {
	suspects, err := getHeuristicSuspectsToVerify(c, heuristicAnalysis)
	if err != nil {
		return err
	}
	for _, suspect := range suspects {
		VerifyCulprit(c, &suspect.GitilesCommit, failedBuildId)
	}
	return nil
}

// In case heuristic analysis returns too many results, we don't want to verify all of them.
// Instead, we want to be selective in what we want to verify.
// For now, we will just take top 3 results of heuristic analysis.
func getHeuristicSuspectsToVerify(c context.Context, heuristicAnalysis *gfim.CompileHeuristicAnalysis) ([]*gfim.Suspect, error) {
	// Getting the suspects for heuristic analysis
	suspects := []*gfim.Suspect{}
	q := datastore.NewQuery("Suspect").Ancestor(datastore.KeyForObj(c, heuristicAnalysis)).Order("-score")
	err := datastore.GetAll(c, q, &suspects)
	if err != nil {
		return nil, err
	}

	// Get top 3 suspects to verify
	nSuspects := 3
	if nSuspects > len(suspects) {
		nSuspects = len(suspects)
	}
	return suspects[:nSuspects], nil
}

// VerifyCulprit checks if a commit is the culprit of a build failure.
func VerifyCulprit(c context.Context, commit *buildbucketpb.GitilesCommit, failedBuildId int64) error {
	// Query Gitiles to get parent commit
	repoUrl := gitiles.GetRepoUrl(c, commit)
	p, err := gitiles.GetParentCommit(c, repoUrl, commit.Id)
	if err != nil {
		return err
	}
	logging.Infof(c, "Verifying culprit with commit %s and parent commit %s", commit.Id, p)
	parentCommit := &buildbucketpb.GitilesCommit{
		Host:    commit.Host,
		Project: commit.Project,
		Ref:     commit.Ref,
		Id:      p,
	}

	// Trigger a rerun with commit and parent commit
	triggerRerun(c, commit, failedBuildId)
	triggerRerun(c, parentCommit, failedBuildId)
	return nil
}

func triggerRerun(c context.Context, commit *buildbucketpb.GitilesCommit, failedBuildId int64) {
	// TODO (nqmtuan): Trigger the rerun build for the commit
}
