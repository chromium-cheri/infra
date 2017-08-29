// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/auth"
)

// AuditStatus is the enum for RelevantCommit.Status.
type AuditStatus int

const (
	auditScheduled AuditStatus = iota
	auditCompleted
	auditCompletedWithViolation
)

// RuleStatus is the enum for RuleResult.RuleResultStatus.
type RuleStatus int

const (
	rulePassed RuleStatus = iota
	ruleFailed
	ruleSkipped
)

// RepoConfig contains the configuration and state for each repository we audit.
type RepoConfig struct {
	RepoURL            string
	BaseRepoURL        string
	GerritURL          string
	BranchName         string
	Name               string `gae:"$id"`
	LastKnownCommit    string
	LastRelevantCommit string
	StartingCommit     string
}

// BaseURL gives the url of the repository excluding the branch.
func (rc *RepoConfig) BaseURL() string {
	return strings.Split(rc.RepoURL, "/+/")[0]
}

// RelevantCommit points to a node in a linked list of commits that have
// been considered relevant by CommitScanner.
type RelevantCommit struct {
	ForRepoConfig          *ds.Key `gae:"$parent"`
	CommitHash             string  `gae:"$id"`
	PreviousRelevantCommit string
	Status                 AuditStatus
	Result                 []*RuleResult
	CommitTime             time.Time
	CommitterAccount       string
	AuthorAccount          string
}

// FromGitiles queries gitiles for the repo indicated in the receiver's RepoURL
// and returns the Commit object that matches the receiver's commit hash and an
// error.
//
// This function will create a new gitiles client for its own use if one is not
// provided in the parameter g.
func (rc *RelevantCommit) FromGitiles(ctx context.Context, g *gitiles.Client) (*gitiles.Commit, error) {
	if g == nil {
		// Decalre on its own to avoid shadowing param g.
		var err error
		g, err = getGitilesClient(ctx)
		if err != nil {
			return nil, err
		}
	}
	cfg := &RepoConfig{}
	ok := ds.PopulateKey(cfg, rc.ForRepoConfig)
	if !ok {
		return nil, errors.Reason("Could not get RepoConfig").Err()
	}
	r, err := g.Log(ctx, cfg.BaseURL(), rc.CommitHash, 1)
	if err != nil {
		return nil, err
	}
	if len(r) != 1 {
		return nil, errors.Reason("Could not get %s from gitiles", rc.CommitHash).Err()
	}
	return &r[0], nil
}

// RuleResult represents the result of applying a single rule to a commit.
type RuleResult struct {
	RuleName         string
	RuleResultStatus RuleStatus
	Message          string
}

//////////////////////////////////////////////////////////
const (
	gitilesScope = "https://www.googleapis.com/auth/gerritcodereview"
)

// getGitilesClient creates a new gitiles client bound to a new http client
// that is bound to an authenticated transport.
func getGitilesClient(ctx context.Context) (*gitiles.Client, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(gitilesScope))
	if err != nil {
		return nil, err
	}
	return &gitiles.Client{Client: &http.Client{Transport: t}}, nil
}
