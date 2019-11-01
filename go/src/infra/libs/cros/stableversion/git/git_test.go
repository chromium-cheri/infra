// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package git

import (
	"context"
	"infra/libs/cros/stableversion/fakes"
	"testing"
)

func TestFetchLatestSHA1(t *testing.T) {
	gerritC := &fakes.GerritAlwaysPanicClient{}
	gitilesC := &fakes.GitilesSingleCommitClient{ID: "xxx-id"}
	ctx := context.Background()
	client, err := CombinedClient(ctx, gerritC, gitilesC, "xxx-project")
	if err != nil {
		t.Error(err)
	}
	resp, err := fetchLatestSHA1(ctx, client)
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
	ctx := context.Background()
	client, err := CombinedClient(ctx, gerritC, gitilesC, "xxx-project")
	if err != nil {
		t.Error(err)
	}
	s, err := client.GetFile(ctx, "xxx-path")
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
	ctx := context.Background()
	client, err := CombinedClient(ctx, gerritC, gitilesC, "xxx-project")
	if err != nil {
		t.Error(err)
	}
	_, err = client.PutFile(ctx, "xxx-path", "xxx-contents", "xxx-subject")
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
