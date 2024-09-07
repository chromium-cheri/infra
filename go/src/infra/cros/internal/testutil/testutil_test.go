// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//go:build linux
// +build linux

package testutil

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"infra/cros/internal/git"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

// createFooBarBaz creates foo bar baz file structure, the greatest file structure on earth
func createFooBarBaz(t *testing.T, root, bazContents string) {
	assert.That(t, os.Mkdir(filepath.Join(root, "foo"), 0755), should.ErrLike(nil))
	assert.That(t, os.Mkdir(filepath.Join(root, "foo", "bar"), 0755), should.ErrLike(nil))
	assert.That(t, ioutil.WriteFile(filepath.Join(root, "foo", "bar", "baz"), []byte(bazContents), 0666), should.ErrLike(nil))
}

// checkFooBarBaz checks the foo bar baz file structure, the greatest file structure on earth
func checkFooBarBaz(t *testing.T, root, bazContents string) {
	_, err := os.Stat(filepath.Join(root, "foo"))
	assert.That(t, err, should.ErrLike(nil))
	_, err = os.Stat(filepath.Join(root, "foo", "bar"))
	assert.That(t, err, should.ErrLike(nil))
	snapshotBazPath := filepath.Join(root, "foo", "bar", "baz")
	_, err = os.Stat(snapshotBazPath)
	assert.That(t, err, should.ErrLike(nil))
	// Check contents of bar/baz.
	contents, err := ioutil.ReadFile(snapshotBazPath)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, string(contents), should.Equal(bazContents))
}

func TestAssertContentsEqual(t *testing.T) {
	foo1, err := ioutil.TempDir("", "nodiff_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(foo1)
	createFooBarBaz(t, foo1, "ヽ༼ຈل͜ຈ༽ﾉ")

	foo2, err := ioutil.TempDir("", "nodiff_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(foo2)
	createFooBarBaz(t, foo2, "ヽ༼ຈل͜ຈ༽ﾉ")

	foo3, err := ioutil.TempDir("", "nodiff_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(foo3)
	createFooBarBaz(t, foo3, "ヽ༼ಠل͜ಠ༽ﾉ")

	assert.That(t, AssertContentsEqual(foo1, foo2), should.ErrLike(nil))
	assert.That(t, AssertContentsEqual(foo1, foo3), should.ErrLike("differ"))
}

func TestAssertContentsEqual_files(t *testing.T) {
	foo, err := ioutil.TempDir("", "nodiff_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(foo)
	same1 := filepath.Join(foo, "same1")
	same2 := filepath.Join(foo, "same2")
	different := filepath.Join(foo, "different")

	assert.That(t, ioutil.WriteFile(same1, []byte("same"), 0644), should.ErrLike(nil))
	assert.That(t, ioutil.WriteFile(same2, []byte("same"), 0644), should.ErrLike(nil))
	assert.That(t, ioutil.WriteFile(different, []byte("different"), 0644), should.ErrLike(nil))

	assert.That(t, AssertContentsEqual(same1, same2), should.ErrLike(nil))
	assert.That(t, AssertContentsEqual(same1, different), should.ErrLike("files differ"))
}

func TestAssertContentsEqual_typeMismatch(t *testing.T) {
	foo1, err := ioutil.TempDir("", "nodiff_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(foo1)

	foo2, err := ioutil.TempDir("", "nodiff_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(foo2)
	filePath := filepath.Join(foo2, "foo")
	assert.That(t, ioutil.WriteFile(filePath, []byte("file contents"), 0644), should.ErrLike(nil))

	assert.That(t, AssertContentsEqual(foo1, filePath), should.ErrLike("is a dir"))
}

func TestAssertGitBranches_success(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "assert_git_branches_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(tmpDir)

	assert.That(t, git.Init(tmpDir, false), should.ErrLike(nil))

	branches := []string{"branch1", "branch2", "branch3", "extra"}
	for _, branch := range branches {
		assert.That(t, git.CreateBranch(tmpDir, branch), should.ErrLike(nil))
		// Empty commit so that branch is not "unborn".
		_, err := git.RunGit(tmpDir, []string{"commit", "-m", "init", "--allow-empty"})
		assert.That(t, err, should.ErrLike(nil))
	}

	assert.That(t, AssertGitBranches(tmpDir, branches[:3]), should.ErrLike(nil))
}

func TestAssertGitBranchesExact_success(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "assert_git_branches_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(tmpDir)

	assert.That(t, git.Init(tmpDir, false), should.ErrLike(nil))

	branches := []string{"branch1", "branch2", "branch3", "branch4"}
	for _, branch := range branches {
		assert.That(t, git.CreateBranch(tmpDir, branch), should.ErrLike(nil))
		// Empty commit so that branch is not "unborn".
		_, err := git.RunGit(tmpDir, []string{"commit", "-m", "init", "--allow-empty"})
		assert.That(t, err, should.ErrLike(nil))
	}

	assert.That(t, AssertGitBranchesExact(tmpDir, append(branches, "branch2")), should.ErrLike(nil))
	assert.That(t, AssertGitBranchesExact(tmpDir, branches[:3]), should.ErrLike("mismatch"))
}

func TestAssertGitBranches_failure(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "assert_git_branches_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(tmpDir)

	assert.That(t, git.Init(tmpDir, false), should.ErrLike(nil))
	assert.That(t, AssertGitBranches(tmpDir, []string{"master", "foo"}), should.ErrLike("mismatch"))
}
