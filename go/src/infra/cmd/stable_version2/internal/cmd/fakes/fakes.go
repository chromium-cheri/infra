// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package fakes

// This is a collection of helper functions for writing tests involving an abstracted
// gerrit client.
//
// Please limit parameters to simple types such as, context.Contexts, gerrit clients themselves,
// ints, strings, &c.

import (
	"context"
	"fmt"
	empty "github.com/golang/protobuf/ptypes/empty"
	timestamp "github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/luci/common/proto/gerrit"
	git "go.chromium.org/luci/common/proto/git"
	"go.chromium.org/luci/common/proto/gitiles"
	grpc "google.golang.org/grpc"
)

// GerritAlwaysPanicClient is a Gerrit Client that panics whenever it's called
type GerritAlwaysPanicClient struct{}

// GetChange always panic
func (g *GerritAlwaysPanicClient) GetChange(ctx context.Context, in *gerrit.GetChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	panic("GerritAlwaysPanicClient::GetChange")
}

// CreateChange always panic
func (g *GerritAlwaysPanicClient) CreateChange(ctx context.Context, in *gerrit.CreateChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	panic("GerritAlwaysPanicClient::CreateChange")
}

// ChangeEditFileContent always panic
func (g *GerritAlwaysPanicClient) ChangeEditFileContent(ctx context.Context, in *gerrit.ChangeEditFileContentRequest, opts ...grpc.CallOption) (*empty.Empty, error) {
	panic("GerritAlwaysPanicClient::ChangeEditFileContent")
}

// DeleteEditFileContent always panic
func (g *GerritAlwaysPanicClient) DeleteEditFileContent(ctx context.Context, in *gerrit.DeleteEditFileContentRequest, opts ...grpc.CallOption) (*empty.Empty, error) {
	panic("GerritAlwaysPanicClient::DeleteEditFileContent")
}

// ChangeEditPublish always panic
func (g *GerritAlwaysPanicClient) ChangeEditPublish(ctx context.Context, in *gerrit.ChangeEditPublishRequest, opts ...grpc.CallOption) (*empty.Empty, error) {
	panic("GerritAlwaysPanicClient::ChangeEditPublish")
}

// SetReview always panic
func (g *GerritAlwaysPanicClient) SetReview(ctx context.Context, in *gerrit.SetReviewRequest, opts ...grpc.CallOption) (*gerrit.ReviewResult, error) {
	panic("GerritAlwaysPanicClient::SetReview")
}

// SubmitChange always panic
func (g *GerritAlwaysPanicClient) SubmitChange(ctx context.Context, in *gerrit.SubmitChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	panic("GerritAlwaysPanicClient::SubmitChange")
}

// AbandonChange always panic
func (g *GerritAlwaysPanicClient) AbandonChange(ctx context.Context, in *gerrit.AbandonChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	panic("GerritAlwaysPanicClient::AbandonChange")
}

// GetMergeable always panic
func (g *GerritAlwaysPanicClient) GetMergeable(ctx context.Context, in *gerrit.GetMergeableRequest, opts ...grpc.CallOption) (*gerrit.MergeableInfo, error) {
	panic("GerritAlwaysPanicClient::GetMergeable")
}

// GitilesAlwaysPanicClient is an implementation of Gitiles that always panics.
type GitilesAlwaysPanicClient struct{}

// Log always panic
func (g *GitilesAlwaysPanicClient) Log(ctx context.Context, in *gitiles.LogRequest, opts ...grpc.CallOption) (*gitiles.LogResponse, error) {
	panic("GitilesAlwaysPanicClient::Log")
}

// Refs always panic
func (g *GitilesAlwaysPanicClient) Refs(ctx context.Context, in *gitiles.RefsRequest, opts ...grpc.CallOption) (*gitiles.RefsResponse, error) {
	panic("GitilesAlwaysPanicClient::Refs")
}

// Archive always panic
func (g *GitilesAlwaysPanicClient) Archive(ctx context.Context, in *gitiles.ArchiveRequest, opts ...grpc.CallOption) (*gitiles.ArchiveResponse, error) {
	panic("GitilesAlwaysPanicClient::Archive")
}

// DownloadFile always panic
func (g *GitilesAlwaysPanicClient) DownloadFile(ctx context.Context, in *gitiles.DownloadFileRequest, opts ...grpc.CallOption) (*gitiles.DownloadFileResponse, error) {
	panic("GitilesAlwaysPanicClient::DownloadFile")
}

// GitilesSingleCommitClient is a minimal gitiles client that stores a single commit
// and "serves" "requests" based on the contents of that commit
type GitilesSingleCommitClient struct {
	ID   string
	Tree string
	// Parents field does not exist because it's a single commit
	AuthorName     string
	AuthorEmail    string
	AuthorTime     *timestamp.Timestamp
	CommitterName  string
	CommitterEmail string
	CommitterTime  *timestamp.Timestamp
	Message        string
	// fields for implementing DownloadPath
	Filepath string
	Contents string
	// delegate
	GitilesAlwaysPanicClient
}

// Log returns a response with the content of the single commit stored in the GitilesSingleCommitClient client
func (g *GitilesSingleCommitClient) Log(ctx context.Context, in *gitiles.LogRequest, opts ...grpc.CallOption) (*gitiles.LogResponse, error) {
	c := &git.Commit{}
	c.Author = &git.Commit_User{}
	c.Committer = &git.Commit_User{}
	c.Id = g.ID
	c.Tree = g.Tree
	c.Author.Name = g.AuthorName
	c.Author.Email = g.AuthorEmail
	c.Author.Time = g.AuthorTime
	c.Committer.Name = g.CommitterName
	c.Committer.Email = g.CommitterEmail
	c.Committer.Time = g.CommitterTime

	l := &gitiles.LogResponse{}
	l.Log = []*git.Commit{c}

	return l, nil
}

// DownloadFile gets the contents of the single file stored in the single commit
func (g *GitilesSingleCommitClient) DownloadFile(ctx context.Context, in *gitiles.DownloadFileRequest, opts ...grpc.CallOption) (*gitiles.DownloadFileResponse, error) {
	if in.Path == g.Filepath {
		return &gitiles.DownloadFileResponse{Contents: g.Contents}, nil
	}
	return nil, fmt.Errorf("path does not exist")
}

// StackClient stores a stack of commits that touch a single file
// it implements both a Gitiles and a Gerrit interface
type StackClient struct {
	Commits             [](*StackClientCommit)
	PendingCommits      map[int64](*StackClientCommit)
	NextCommitID        float64
	NextChangeID        int64
	NextPendingChangeID int64
	GitilesAlwaysPanicClient
	GerritAlwaysPanicClient
}

// StackClientCommit is a commit in the stack client.
type StackClientCommit struct {
	ID          string
	Tree        string
	Parents     []string
	Message     string
	FileContent string
}

// freshCommitId generates a commit Id that's guaranteed not be used
// for any other commits inside the same StackClient
func (s *StackClient) freshCommitID() string {
	defer func() {
		s.NextCommitID += 1.0
	}()
	return fmt.Sprintf("commit-id-%f", s.NextCommitID)
}

func extendPendingCommitsOrPanic(s *StackClient, key int64, value *StackClientCommit) {
	if s == nil {
		panic("stackclient cannot be nil")
	}
	if s.PendingCommits == nil {
		s.PendingCommits = make(map[int64]*StackClientCommit)
	}
	s.PendingCommits[key] = value
}

func topCommit(s *StackClient) (*StackClientCommit, error) {
	if len(s.Commits) == 0 {
		return nil, fmt.Errorf("StackClient has no commits")
	}
	return s.Commits[-1+len(s.Commits)], nil
}

// Log returns a message describing every commit in the repo
func (s *StackClient) Log(ctx context.Context, in *gitiles.LogRequest, opts ...grpc.CallOption) (*gitiles.LogResponse, error) {
	values := make([]*git.Commit, len(s.Commits))
	for i, commit := range s.Commits {
		value := &git.Commit{}
		value.Id = commit.ID
		value.Tree = commit.Tree
		value.Parents = commit.Parents
		// Author not implemented
		// Committer not implemented
		value.Message = commit.Message
		// TreeDiff not implemented
		values[i] = value
	}
	l := &gitiles.LogResponse{}
	l.Log = values
	return l, nil
}

// CreateChange creates a new pending commit in the stack client
func (s *StackClient) CreateChange(ctx context.Context, in *gerrit.CreateChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	var commit *StackClientCommit
	defer func() {
		s.NextPendingChangeID++
	}()
	parents := []string{}
	if len(s.Commits) > 0 {
		parents = []string{s.Commits[-1+len(s.Commits)].ID}
	}
	commit = &StackClientCommit{
		ID:      s.freshCommitID(),
		Tree:    in.BaseCommit,
		Parents: parents,
		Message: in.Subject,
	}
	extendPendingCommitsOrPanic(s, s.NextPendingChangeID, commit)
	ci := &gerrit.ChangeInfo{}
	ci.Number = s.NextPendingChangeID
	ci.Status = gerrit.ChangeInfo_NEW
	return ci, nil
}

// ChangeEditFileContent changes the content of the single file in the stack client
func (s *StackClient) ChangeEditFileContent(ctx context.Context, in *gerrit.ChangeEditFileContentRequest, opts ...grpc.CallOption) (*empty.Empty, error) {
	s.PendingCommits[in.Number].FileContent = string(in.Content)
	return &empty.Empty{}, nil
}

// ChangeEditPublish does nothing, but satisfies with ChangeEditPublish interface
func (s *StackClient) ChangeEditPublish(ctx context.Context, in *gerrit.ChangeEditPublishRequest, opts ...grpc.CallOption) (*empty.Empty, error) {
	// do nothing successfully
	return &empty.Empty{}, nil
}

// GetChange does nothing, but satisfies the GetChange interface
func (s *StackClient) GetChange(ctx context.Context, in *gerrit.GetChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	// do nothing successfully
	return &gerrit.ChangeInfo{}, nil
}

// SetReview does nothing, but satisfies the SetReview interface
func (s *StackClient) SetReview(ctx context.Context, in *gerrit.SetReviewRequest, opts ...grpc.CallOption) (*gerrit.ReviewResult, error) {
	// do nothing successfully
	return &gerrit.ReviewResult{}, nil
}

// SubmitChange finds the pending commit with the matching number and moves it to the list of commits
// after being submitted, the pending commit is then deleted.
func (s *StackClient) SubmitChange(ctx context.Context, in *gerrit.SubmitChangeRequest, opts ...grpc.CallOption) (*gerrit.ChangeInfo, error) {
	commit, ok := s.PendingCommits[in.Number]
	if !ok {
		panic("commit not found")
	}
	defer func() {
		delete(s.PendingCommits, in.Number)
	}()
	s.Commits = append(s.Commits, commit)
	return &gerrit.ChangeInfo{}, nil
}
