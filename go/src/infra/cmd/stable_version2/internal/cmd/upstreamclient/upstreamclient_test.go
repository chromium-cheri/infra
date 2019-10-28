// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package upstreamclient

import (
	"context"
	"infra/cmd/stable_version2/internal/cmd/environment"
	"infra/cmd/stable_version2/internal/cmd/fakes"
	"testing"
)

func TestFetchLatestSHA1(t *testing.T) {
	gerritC := &fakes.GerritAlwaysPanicClient{}
	gitilesC := &fakes.GitilesSingleCommitClient{ID: "xxx-id"}
	e := &environment.Environment{}
	ctx := context.Background()
	resp, err := fetchLatestSHA1(ctx, &C{gerritC, gitilesC}, e)
	if err != nil {
		t.Error(err)
	}
	if resp != "xxx-id" {
		t.Errorf("expected: xxx-id got: %s", resp)
	}
}

func TestGetPath(t *testing.T) {
	gerritC := &fakes.GerritAlwaysPanicClient{}
	gitilesC := &fakes.GitilesSingleCommitClient{ID: "xxx-id", Filepath: "xxx-path", Contents: "xxx-contents"}
	e := &environment.Environment{Path: "xxx-path"}
	ctx := context.Background()
	s, err := GetPath(ctx, &C{gerritC, gitilesC}, e)
	if err != nil {
		t.Error(err)
	}
	if s != "xxx-contents" {
		t.Errorf("expected: xxx-contents got: %s", s)
	}
}

func TestPutPash(t *testing.T) {
	stackC := &fakes.StackClient{}
	gerritC := stackC
	gitilesC := stackC
	newCommit := &fakes.StackClientCommit{
		ID:   "xxx-first-commit-hash",
		Tree: "xxx-first-commit-tree",
	}
	stackC.Commits = []*fakes.StackClientCommit{newCommit}
	e := &environment.Environment{}
	ctx := context.Background()
	err := PutPath(ctx, &C{gerritC, gitilesC}, e, "xxx-contents", "xxx-subject")
	if err != nil {
		t.Error(err)
	}
	if len(stackC.Commits) < 2 {
		t.Errorf("stackC should have at least two commits")
	}
	if len(stackC.Commits) > 2 {
		t.Errorf("stackC should have at most two commits")
	}
	if stackC.Commits[-1+len(stackC.Commits)].FileContent != "xxx-contents" {
		t.Errorf("stackC has wrong last commit")
	}
}
