// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/common/testing/testfs"

	. "github.com/luci/luci-go/common/testing/assertions"
	. "github.com/smartystreets/goconvey/convey"
)

// TestFindSystemGit tests the ability to locate the "git" command in PATH.
//
// This test is NOT parallel-safe, as it modifies the process-global PATH
// environment variable.
func TestFindSystemGit(t *testing.T) {
	// Protect absolutely against PATH modifications in this test.
	origPATH := os.Getenv("PATH")
	defer func() {
		if err := os.Setenv("PATH", origPATH); err != nil {
			t.Fatalf("Failed to restore PATH: %s", err)
		}
	}()

	var selfEXESuffix, otherEXESuffix string
	if runtime.GOOS == "windows" {
		selfEXESuffix = ".exe"
		otherEXESuffix = ".bat"
	}

	Convey(`With a fake PATH setup`, t, testfs.MustWithTempDir(t, "git_find", func(tdir string) {
		createExecutable := func(relPath string) (dir string, path string) {
			path = filepath.Join(tdir, filepath.FromSlash(relPath))
			dir = filepath.Dir(path)
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatalf("Failed to create base directory [%s]: %s", dir, err)
			}
			if err := ioutil.WriteFile(path, []byte("fake"), 0755); err != nil {
				t.Fatalf("Failed to create executable: %s", err)
			}
			return
		}
		// Construct a fake filesystem rooted in "tdir".
		selfDir, selfGit := createExecutable("self/git" + selfEXESuffix)
		fooDir, fooGit := createExecutable("foo/git" + otherEXESuffix)
		barDir, _ := createExecutable("bar/git" + otherEXESuffix)
		otherDir, _ := createExecutable("other/not_git")
		nonexistDir := filepath.Join(tdir, "nonexist")

		env := environ.System()
		setPATH := func(v ...string) {
			path := strings.Join(v, string(os.PathListSeparator))
			env.Set("PATH", path)
		}

		Convey(`Can identify the next Git with it follows self in PATH.`, func() {
			setPATH(selfDir, fooDir, barDir, otherDir, nonexistDir)
			git, err := findSystemGit(selfGit, env)
			So(err, ShouldBeNil)
			So(git, shouldBeSameFileAs, fooGit)
		})

		Convey(`Can identify the next Git when it precedes self in PATH.`, func() {
			setPATH(fooDir, selfDir, barDir, otherDir, nonexistDir)
			git, err := findSystemGit(selfGit, env)
			So(err, ShouldBeNil)
			So(git, shouldBeSameFileAs, fooGit)
		})

		Convey(`Will fail if cannot find another Git in PATH.`, func() {
			setPATH(selfDir, otherDir, nonexistDir)
			_, err := findSystemGit(selfGit, env)
			So(err, ShouldErrLike, "could not find system Git")
		})

		Convey(`When a symlink is created`, func() {
			conveyFn := Convey
			if err := os.Symlink(selfGit, filepath.Join(otherDir, filepath.Base(selfGit))); err != nil {
				t.Logf("Failed to create symlink; skipping symlink test: %s", err)
				conveyFn = SkipConvey
			}

			conveyFn(`Will ignore symlink because it's the same file.`, func() {
				setPATH(selfDir, otherDir, fooDir, barDir)
				git, err := findSystemGit(selfGit, env)
				So(err, ShouldBeNil)
				So(git, shouldBeSameFileAs, fooGit)
			})
		})
	}))
}

func TestRemoveDuplicatesFromPATH(t *testing.T) {
	t.Parallel()

	Convey(`Testing removeDuplicatesFromPATH`, t, func() {
		makePATH := func(comps ...string) string {
			return strings.Join(comps, string(os.PathListSeparator))
		}

		for _, tc := range []struct {
			path []string
			exp  []string
		}{
			{nil, nil},

			{
				[]string{"foo", "bar", "foo", "baz", "bar"},
				[]string{"foo", "bar", "baz"},
			},
		} {
			beforePATH := makePATH(tc.path...)
			prunedPATH := makePATH(tc.exp...)

			Convey(fmt.Sprintf(`Prunes %s => %s`, beforePATH, prunedPATH), func() {
				So(removeDuplicatesFromPATH(beforePATH), ShouldEqual, prunedPATH)
			})
		}
	})
}

func shouldBeSameFileAs(actual interface{}, expected ...interface{}) string {
	aPath, ok := actual.(string)
	if !ok {
		return "actual must be a path string"
	}

	if len(expected) != 1 {
		return "exactly one expected path string must be provided"
	}
	expPath, ok := expected[0].(string)
	if !ok {
		return "expected must be a path string"
	}

	aSt, err := os.Stat(aPath)
	if err != nil {
		return fmt.Sprintf("failed to stat actual [%s]: %s", aPath, err)
	}
	expSt, err := os.Stat(expPath)
	if err != nil {
		return fmt.Sprintf("failed to stat expected [%s]: %s", expPath, err)
	}

	if !os.SameFile(aSt, expSt) {
		return fmt.Sprintf("[%s] is not the same file as [%s]", expPath, aPath)
	}
	return ""
}
