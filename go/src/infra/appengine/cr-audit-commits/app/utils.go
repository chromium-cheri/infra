// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"

	"golang.org/x/net/context"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/api/gitiles"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/auth"
)

// TODO(robertocn): Move this to the gitiles library.
const (
	gitilesScope = "https://www.googleapis.com/auth/gerritcodereview"
)

// getGitilesClient creates a new gitiles client bound to a new http client
// that is bound to an authenticated transport.
func getGitilesClient(ctx context.Context) (*gitiles.Client, error) {
	httpClient, err := getAuthenticatedHTTPClient(ctx)
	if err != nil {
		return nil, err
	}
	return &gitiles.Client{Client: httpClient}, nil
}

func getAuthenticatedHTTPClient(ctx context.Context) (*http.Client, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf, auth.WithScopes(gitilesScope))
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: t}, nil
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
	ok := ds.PopulateKey(cfg, rc.RepoConfigKey)
	if !ok {
		return nil, errors.Reason("Could not get RepoConfig").Err()
	}
	r, err := g.Log(ctx, cfg.BaseRepoURL, rc.CommitHash, 1)
	if err != nil {
		return nil, err
	}
	if len(r) != 1 {
		return nil, errors.Reason("Could not get %s from gitiles", rc.CommitHash).Err()
	}
	return &r[0], nil
}
