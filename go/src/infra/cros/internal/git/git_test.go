// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package git

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"infra/cros/internal/cmd"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestRunGit_success(t *testing.T) {
	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "myrepo",
		ExpectedCmd: []string{"git", "log"},
		Stdout:      "success",
	}

	output, err := RunGit("myrepo", []string{"log"})
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, output.Stdout, should.Equal("success"))
}

func TestRunGit_error(t *testing.T) {
	fe := errors.New("failed to run log")

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "myrepo",
		ExpectedCmd: []string{"git", "log"},
		Stdout:      "I don't feel so go--",
		Stderr:      "sudden death",
		FailCommand: true,
		FailError:   fe,
	}

	output, err := RunGit("myrepo", []string{"log"})
	assert.That(t, err, should.ErrLike(fe))
	assert.That(t, output.Stderr, should.Equal("sudden death"))
}

func TestStripRefsHead(t *testing.T) {
	assert.That(t, StripRefsHead("refs/heads/foo"), should.Equal("foo"))
	assert.That(t, StripRefsHead("foo"), should.Equal("foo"))
}

func TestStripRefs(t *testing.T) {
	assert.That(t, StripRefs("refs/remotes/origin/foo"), should.Equal("foo"))
	assert.That(t, StripRefs("refs/heads/foo"), should.Equal("foo"))
	assert.That(t, StripRefs("foo"), should.Equal("foo"))
}

func TestNormalizeRef(t *testing.T) {
	assert.That(t, NormalizeRef("refs/heads/foo"), should.Equal("refs/heads/foo"))
	assert.That(t, NormalizeRef("foo"), should.Equal("refs/heads/foo"))
}

func TestIsSHA(t *testing.T) {
	assert.That(t, IsSHA("4f4fad584e9c2735af5131f15b697376a3327de5"), should.BeTrue)
	assert.That(t, !IsSHA("refs/heads/master"), should.BeTrue)
}

func TestGetCurrentBranch_success(t *testing.T) {
	fakeGitRepo := "top-secret-project"
	fakeGitData := "refs/heads/current-branch"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		Stdout:      fakeGitData,
	}
	assert.That(t, GetCurrentBranch(fakeGitRepo), should.Equal("current-branch"))
}

func TestGetCurrentBranch_failure(t *testing.T) {
	CommandRunnerImpl = cmd.FakeCommandRunner{
		FailCommand: true,
	}
	assert.That(t, GetCurrentBranch("project"), should.Equal(""))
}

func TestMatchBranchName_success(t *testing.T) {
	fakeGitRepo := "top-secret-project"
	fakeGitData := "e9cb56bd9af9365b43f82cecf28cc76d49df1f72  refs/heads/foo\n" +
		"f9c1bb630f4475058d4a9db4aea52fc89d8f7b0d  refs/heads/bar\n" +
		"2102915989de21d9251c11f0a7b5307e175e7677  refs/heads/foobar\n" +
		"04975f9439ff75502b33d9491155692736e05b07  refs/heads/baz\n"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "show-ref"},
		ExpectedDir: fakeGitRepo,
		Stdout:      fakeGitData,
	}

	expectedMatches := []string{"refs/heads/foo", "refs/heads/foobar"}
	branches, err := MatchBranchName(fakeGitRepo, regexp.MustCompile("Foo"))
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, expectedMatches, should.Match(branches))

	expectedMatches = []string{"refs/heads/foo"}
	branches, err = MatchBranchName(fakeGitRepo, regexp.MustCompile("Foo$"))
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, expectedMatches, should.Match(branches))
}

func TestMatchBranchNameWithNamespace_success(t *testing.T) {
	fakeGitRepo := "top-secret-project"
	fakeGitData := "e9cb56bd9af9365b43f82cecf28cc76d49df1f72  refs/changes/foo\n" +
		"f9c1bb630f4475058d4a9db4aea52fc89d8f7b0d  refs/changes/bar\n" +
		"2102915989de21d9251c11f0a7b5307e175e7677  refs/heads/foobar\n" +
		"04975f9439ff75502b33d9491155692736e05b07  refs/heads/baz\n"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "show-ref"},
		ExpectedDir: fakeGitRepo,
		Stdout:      fakeGitData,
	}

	expectedMatches := []string{"foobar"}
	pattern := regexp.MustCompile("FOO")
	namespace := regexp.MustCompile("refs/heads/")
	branches, err := MatchBranchNameWithNamespace(fakeGitRepo, pattern, namespace)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, expectedMatches, should.Match(branches))
}

func TestGetRepoRevision(t *testing.T) {
	sha := "6446dfef4b55689046395c2db7ba7c35377927fe"
	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "rev-parse", "HEAD"},
		ExpectedDir: "project",
		Stdout:      sha,
	}
	res, err := GetGitRepoRevision("project", "")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, res, should.Equal(sha))
}

func TestIsReachable_true(t *testing.T) {
	fakeGitRepo := "gitRepo"
	toRef := "beef"
	fromRef := "deaf"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "merge-base", "--is-ancestor", toRef, fromRef},
		ExpectedDir: fakeGitRepo,
	}

	ok, err := IsReachable(fakeGitRepo, toRef, fromRef)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, ok, should.BeTrue)
}

func TestIsReachable_false(t *testing.T) {
	fakeGitRepo := "gitRepo"
	toRef := "beef"
	fromRef := "deaf"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "merge-base", "--is-ancestor", toRef, fromRef},
		ExpectedDir: fakeGitRepo,
		FailCommand: true,
		FailError:   errors.New("exit status 1"),
	}

	ok, err := IsReachable(fakeGitRepo, toRef, fromRef)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, ok, should.BeFalse)
}

func TestIsReachable_self(t *testing.T) {
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))
	// Make commit.
	commit, err := CommitEmpty(tmpDir, "empty commit")
	assert.That(t, err, should.ErrLike(nil))
	// Check that a SHA is reachable from itself.
	ok, err := IsReachable(tmpDir, commit, commit)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, ok, should.BeTrue)
}

func TestCreateBranch(t *testing.T) {
	fakeGitRepo := "top-secret-project"
	branchName := "project z"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "checkout", "-B", branchName},
	}
	assert.That(t, CreateBranch(fakeGitRepo, branchName), should.ErrLike(nil))
}

func TestCreateTrackingBranch(t *testing.T) {
	fakeGitRepo := "repo"
	branchName := "branch"
	remoteRef := RemoteRef{
		Remote: "remote",
		Ref:    "master",
	}
	refspec := fmt.Sprintf("%s/%s", remoteRef.Remote, remoteRef.Ref)

	CommandRunnerImpl = &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "fetch", remoteRef.Remote, remoteRef.Ref},
			},
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "checkout", "-b", branchName, "-t", refspec},
			},
		},
	}

	err := CreateTrackingBranch(fakeGitRepo, branchName, remoteRef)
	assert.That(t, err, should.ErrLike(nil))
}

func TestCommitAll(t *testing.T) {
	fakeGitRepo := "repo"
	commitMsg := "commit"

	CommandRunnerImpl = &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "add", "-A"},
			},
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "commit", "-m", commitMsg},
			},
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "rev-parse", "HEAD"},
				Stdout:      "abcde12345\n\n\t\n",
			},
		},
	}

	commit, err := CommitAll(fakeGitRepo, commitMsg)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, commit, should.Equal("abcde12345"))
}

func TestCommitEmpty(t *testing.T) {
	fakeGitRepo := "repo"
	commitMsg := "commit"

	CommandRunnerImpl = &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "commit", "-m", commitMsg, "--allow-empty"},
			},
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "rev-parse", "HEAD"},
				Stdout:      "abcde12345\n\n\t\n",
			},
		},
	}

	commit, err := CommitEmpty(fakeGitRepo, commitMsg)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, commit, should.Equal("abcde12345"))
}

func TestPushRef(t *testing.T) {
	fakeGitRepo := "repo"
	localRef := "commitId"

	remoteRef := RemoteRef{
		Remote: "remote",
		Ref:    "ref",
	}

	pushStr := fmt.Sprintf("%s:%s", localRef, remoteRef.Ref)
	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "push", remoteRef.Remote, pushStr, "--dry-run", "--force"},
	}

	err := PushRef(fakeGitRepo, localRef, remoteRef, DryRun(), Force())
	assert.That(t, err, should.ErrLike(nil))
}

func TestInit(t *testing.T) {
	fakeGitRepo := "top-secret-project"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "init"},
	}
	assert.That(t, Init(fakeGitRepo, false), should.ErrLike(nil))
}

func TestInit_bare(t *testing.T) {
	fakeGitRepo := "top-secret-project"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "init", "--bare"},
	}
	assert.That(t, Init(fakeGitRepo, true), should.ErrLike(nil))
}

func TestGetRemotes(t *testing.T) {
	fakeGitRepo := "repo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "remote"},
		Stdout:      "origin\ncros\n",
	}
	remotes, err := GetRemotes(fakeGitRepo)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, remotes, should.Match([]string{"origin", "cros"}))
}

func TestGetRemoteHostAndProject(t *testing.T) {
	fakeGitRepo := "repo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "ls-remote", "--get-url"},
		Stdout:      "https://chromium.googlesource.com/chromiumos/project1\n",
	}

	host, project, err := GetRemoteHostAndProject(fakeGitRepo)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, "chromium.googlesource.com", should.Equal(host))
	assert.That(t, "chromiumos/project1", should.Equal(project))
}

func TestGetRemoteHostAndProjectMalformedURL(t *testing.T) {
	fakeGitRepo := "repo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "ls-remote", "--get-url"},
		Stdout:      "https://badurl\n",
	}

	_, _, err := GetRemoteHostAndProject(fakeGitRepo)
	assert.That(t, err, should.ErrLike(`url "https://badurl" did not match regex`))
}

func TestGetRepoRelativePath(t *testing.T) {
	fakeGitRepo := "repo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "ls-files", "--full-name", "--error-unmatch", "./test.txt"},
		Stdout:      "a/b/test.txt\n",
	}

	relativePath, err := GetRepoRelativePath(fakeGitRepo, "./test.txt")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, "a/b/test.txt", should.Equal(relativePath))
}

func TestGetRepoRelativePathMissingFile(t *testing.T) {
	fakeGitRepo := "repo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "ls-files", "--full-name", "--error-unmatch", "./test.txt"},
		FailError:   errors.New("pathspec './test.txt' did not match any file(s) known to git"),
		FailCommand: true,
	}

	_, err := GetRepoRelativePath(fakeGitRepo, "./test.txt")
	assert.That(t, err, should.ErrLike("`git ls-files ./test.txt` failed, is ./test.txt part of the index or working tree?"))
}

func TestAddRemote(t *testing.T) {
	fakeGitRepo := "repo"
	remoteName := "remote"
	remoteLoc := "remote/"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "remote", "add", remoteName, remoteLoc},
	}
	assert.That(t, AddRemote(fakeGitRepo, remoteName, remoteLoc), should.ErrLike(nil))
}

func TestCheckout(t *testing.T) {
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))
	// Create first branch.
	assert.That(t, CreateBranch(tmpDir, "branch1"), should.ErrLike(nil))
	// In order for the ref to be created, need to commit something.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	_, err := CommitAll(tmpDir, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Create second branch (will switch to this branch).
	assert.That(t, CreateBranch(tmpDir, "branch2"), should.ErrLike(nil))
	// Try checking out a nonexistent branch.
	assert.That(t, Checkout(tmpDir, "branch3"), should.ErrLike("did not match any"))
	// Try checking out the first branch.
	assert.That(t, Checkout(tmpDir, "branch1"), should.ErrLike(nil))
}

func TestCherryPick(t *testing.T) {
	ctx := context.Background()
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))

	// Create first branch.
	assert.That(t, CreateBranch(tmpDir, "branch1"), should.ErrLike(nil))

	// Create two commits on the first branch.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	sha1, err := CommitAll(tmpDir, "commit1")
	assert.That(t, err, should.ErrLike(nil))

	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "bar"), []byte("bar"), 0644), should.ErrLike(nil))
	sha2, err := CommitAll(tmpDir, "commit2")
	assert.That(t, err, should.ErrLike(nil))

	// Create second branch based off the first commit (will switch to this branch).
	assert.That(t, Checkout(tmpDir, sha1), should.ErrLike(nil))
	assert.That(t, CreateBranch(tmpDir, "branch2"), should.ErrLike(nil))

	// Cherry pick the second commit to the branch.
	assert.That(t, CherryPick(ctx, tmpDir, sha2), should.ErrLike(nil))

	// Cherry picking a non-existent commit returns an error.
	assert.That(t, CherryPick(ctx, tmpDir, "badsha"), should.ErrLike("failed to cherry pick: fatal: bad revision 'badsha'"))
}

func TestMerge(t *testing.T) {
	ctx := context.Background()
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))

	// Create first branch.
	assert.That(t, CreateBranch(tmpDir, "branch1"), should.ErrLike(nil))

	// Create three commits on the first branch.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	sha1, err := CommitAll(tmpDir, "commit1")
	assert.That(t, err, should.ErrLike(nil))

	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "bar"), []byte("bar"), 0644), should.ErrLike(nil))
	sha2, err := CommitAll(tmpDir, "commit2")
	assert.That(t, err, should.ErrLike(nil))

	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "baz"), []byte("baz"), 0644), should.ErrLike(nil))
	sha3, err := CommitAll(tmpDir, "commit3")
	assert.That(t, err, should.ErrLike(nil))

	// Create second branch based off the first commit (will switch to this branch).
	assert.That(t, Checkout(tmpDir, sha1), should.ErrLike(nil))
	assert.That(t, CreateBranch(tmpDir, "branch2"), should.ErrLike(nil))

	// Merge the second commit to the branch.
	assert.That(t, Merge(ctx, tmpDir, sha2), should.ErrLike(nil))

	// Create a new commit on the second branch that conflicts with the third
	// commit on the first branch.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "baz"), []byte("other"), 0644), should.ErrLike(nil))
	_, err = CommitAll(tmpDir, "commit3 conflict")
	assert.That(t, err, should.ErrLike(nil))

	// Merging commit3 returns an error.
	assert.That(t, Merge(ctx, tmpDir, sha3), should.ErrLike("failed to merge"))

	// Abort the merge.
	assert.That(t, MergeAbort(ctx, tmpDir), should.ErrLike(nil))
}

func TestDeleteBranch_success(t *testing.T) {
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	branchName := "newbranch"
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))
	// Create master branch.
	assert.That(t, CreateBranch(tmpDir, "master"), should.ErrLike(nil))
	// In order for the ref to be created, need to commit something.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	_, err := CommitAll(tmpDir, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Create branch to be deleted.
	assert.That(t, CreateBranch(tmpDir, branchName), should.ErrLike(nil))
	// Switch back to master.
	assert.That(t, Checkout(tmpDir, "master"), should.ErrLike(nil))
	err = DeleteBranch(tmpDir, branchName, true)
	assert.That(t, err, should.ErrLike(nil))
}

func TestDeleteBranch_inBranch(t *testing.T) {
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	branchName := "newbranch"
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))
	// Create branch.
	assert.That(t, CreateBranch(tmpDir, branchName), should.ErrLike(nil))
	err := DeleteBranch(tmpDir, branchName, true)
	switch {
	case err == nil:
		t.Error("error is unexpectedly nil")
	case strings.Contains(err.Error(), "checked out") || strings.Contains(err.Error(), "worktree"):
		// No problem. Git operation was blocked for a good reason.
	default:
		t.Errorf("unexpected error: %s", err)
	}
}

func TestDeleteBranch_unmerged(t *testing.T) {
	CommandRunnerImpl = cmd.RealCommandRunner{}
	tmpDir := t.TempDir()
	branchName := "newbranch"
	// Create repo.
	assert.That(t, Init(tmpDir, false), should.ErrLike(nil))
	// Create master branch.
	assert.That(t, CreateBranch(tmpDir, "master"), should.ErrLike(nil))
	// In order for the ref to be created, need to commit something.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	_, err := CommitAll(tmpDir, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Create test branch.
	assert.That(t, CreateBranch(tmpDir, branchName), should.ErrLike(nil))
	// Make a change to branch.
	assert.That(t, ioutil.WriteFile(filepath.Join(tmpDir, "bar"), []byte("bar"), 0644), should.ErrLike(nil))
	_, err = CommitAll(tmpDir, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Switch back to master.
	assert.That(t, Checkout(tmpDir, "master"), should.ErrLike(nil))
	// Should not be able to delete.
	assert.That(t, DeleteBranch(tmpDir, branchName, false), should.ErrLike("fully merged"))
}

func TestClone(t *testing.T) {
	dest := "foo/bar"
	remote := "remote"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "clone", remote, "bar"},
	}
	assert.That(t, Clone(remote, dest), should.ErrLike(nil))

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "clone", remote, "bar", "--depth", "10"},
	}
	assert.That(t, Clone(remote, dest, Depth(10)), should.ErrLike(nil))
}

func TestFetch(t *testing.T) {
	remote := "origin"
	refspec := "refs/changes/56/123456/2"
	gitRepo := "foo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "fetch", remote, refspec},
	}
	assert.That(t, Fetch(gitRepo, remote, refspec), should.ErrLike(nil))

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "fetch", remote, refspec, "--depth", "10"},
	}
	assert.That(t, Fetch(gitRepo, remote, refspec, Depth(10)), should.ErrLike(nil))
}

func TestRemoteBranches(t *testing.T) {
	CommandRunnerImpl = cmd.RealCommandRunner{}
	local := t.TempDir()
	remote := t.TempDir()
	// Create repos.
	assert.That(t, Init(local, false), should.ErrLike(nil))
	assert.That(t, Init(remote, false), should.ErrLike(nil))
	// Create local master branch.
	assert.That(t, CreateBranch(local, "master"), should.ErrLike(nil))
	// In order for the ref to be created, need to commit something.
	assert.That(t, ioutil.WriteFile(filepath.Join(local, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	_, err := CommitAll(local, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Add remote.
	assert.That(t, AddRemote(local, "remote", remote), should.ErrLike(nil))
	// Create remote branches.
	remoteRef := RemoteRef{
		Remote: "remote",
		Ref:    "foo",
	}

	assert.That(t, PushRef(local, "HEAD", remoteRef, Force()), should.ErrLike(nil))
	remoteRef.Ref = "bar"
	assert.That(t, PushRef(local, "HEAD", remoteRef, Force()), should.ErrLike(nil))

	branches, err := RemoteBranches(local, "remote")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, branches, should.Contain("foo"))
	assert.That(t, branches, should.Contain("bar"))
	assert.That(t, len(branches), should.Equal(2))
	ok, err := RemoteHasBranch(local, "remote", "foo")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, ok, should.BeTrue)
	ok, err = RemoteHasBranch(local, "remote", "baz")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, ok, should.BeFalse)
}

func TestResolveRemoteSymbolicRef(t *testing.T) {
	remote := "remote"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "ls-remote", "-q", "--symref", "--exit-code", remote, "HEAD"},
		Stdout:      "ref: refs/heads/main\tHEAD\n5f6803b100bb3cd0f534e96e88c91373e8ed1c44\tHEAD\n",
	}
	ref, err := ResolveRemoteSymbolicRef("foo", remote, "HEAD")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, ref, should.Equal("refs/heads/main"))
}

func TestForceOpt(t *testing.T) {
	fakeGitRepo := "repo"
	localRef := "commitId"

	remoteRef := RemoteRef{
		Remote: "remote",
		Ref:    "ref",
	}

	pushStr := fmt.Sprintf("%s:%s", localRef, remoteRef.Ref)
	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "push", remoteRef.Remote, pushStr, "--force"},
	}

	assert.That(t, PushRef(fakeGitRepo, localRef, remoteRef, Force()), should.ErrLike(nil))

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "push", remoteRef.Remote, pushStr},
	}

	assert.That(t, PushRef(fakeGitRepo, localRef, remoteRef, ForceIf(false)), should.ErrLike(nil))
	assert.That(t, PushRef(fakeGitRepo, localRef, remoteRef), should.ErrLike(nil))
}

func TestDryRunOpt(t *testing.T) {
	fakeGitRepo := "repo"
	localRef := "commitId"

	remoteRef := RemoteRef{
		Remote: "remote",
		Ref:    "ref",
	}

	pushStr := fmt.Sprintf("%s:%s", localRef, remoteRef.Ref)
	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "push", remoteRef.Remote, pushStr, "--dry-run"},
	}

	assert.That(t, PushRef(fakeGitRepo, localRef, remoteRef, DryRun()), should.ErrLike(nil))

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: fakeGitRepo,
		ExpectedCmd: []string{"git", "push", remoteRef.Remote, pushStr},
	}

	assert.That(t, PushRef(fakeGitRepo, localRef, remoteRef, DryRunIf(false)), should.ErrLike(nil))
	assert.That(t, PushRef(fakeGitRepo, localRef, remoteRef), should.ErrLike(nil))
}

func TestNoTagsOpts(t *testing.T) {
	remote := "origin"
	refspec := "refs/changes/56/123456/2"
	gitRepo := "foo"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "fetch", remote, refspec},
	}
	assert.That(t, Fetch(gitRepo, remote, refspec, NoTagsIf(false)), should.ErrLike(nil))

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "fetch", remote, refspec, "--no-tags"},
	}
	assert.That(t, Fetch(gitRepo, remote, refspec, NoTags()), should.ErrLike(nil))
}

func TestRefs(t *testing.T) {
	expectedRefMap := make(map[string]string)
	expectedRefMap["refs/for/foo%submit"] = "ab8bc0fea57e061c8467d9d672f94fe68e0fa4a4"
	expectedRefMap["refs/heads/foo"] = "edd456bdc3bec30375592f45dca211289875aeb6"
	expectedRefMap["refs/heads/bar"] = "ad863d57e01bfa6314a6f77d6be94a953930a840"
	expectedRefMap["refs/heads/main"] = "9a272e399e0119a316928dc66203f73556d92de7"

	CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedDir: "foo",
		ExpectedCmd: []string{"git", "show-ref"},
		Stdout: `ab8bc0fea57e061c8467d9d672f94fe68e0fa4a4 refs/for/foo%submit
		edd456bdc3bec30375592f45dca211289875aeb6 refs/heads/foo
		ad863d57e01bfa6314a6f77d6be94a953930a840 refs/heads/bar
		9a272e399e0119a316928dc66203f73556d92de7 refs/heads/main
		`,
	}

	refMap, err := Refs("foo")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, expectedRefMap, should.Match(refMap))
}
