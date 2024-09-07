// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//go:build linux
// +build linux

package branch

import (
	"testing"

	cv "infra/cros/internal/chromeosversion"
	"infra/cros/internal/cmd"
	"infra/cros/internal/git"
)

func TestExtractBuildNum(t *testing.T) {
	assert.That(t, ExtractBuildNum("release-R90-13816.B"), should.Equal(13816))
	assert.That(t, ExtractBuildNum("stabilize-nocturne-10986.B"), should.Equal(10986))
	assert.That(t, ExtractBuildNum("stabilize-5116.113.B"), should.Equal(5116))
	assert.That(t, ExtractBuildNum("stabilize-ambassador-13597.79.B"), should.Equal(13597))
	assert.That(t, ExtractBuildNum("firmware-eve-campfire-9584.131.B"), should.Equal(9584))
	assert.That(t, ExtractBuildNum("factory-rammus-11289.B"), should.Equal(11289))
	assert.That(t, ExtractBuildNum("main"), should.Equal(-1))
	assert.That(t, ExtractBuildNum("foo"), should.Equal(-1))
}

func TestParseBuildspec(t *testing.T) {
	expected := cv.VersionInfo{
		ChromeBranch:      85,
		BuildNumber:       13277,
		BranchBuildNumber: 0,
		PatchNumber:       0,
	}

	vinfo, err := ParseBuildspec("85/13277.0.0.xml")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, cv.VersionsEqual(expected, *vinfo), should.BeTrue)

	vinfo, err = ParseBuildspec("85/13277.0.0")
	assert.That(t, err != nil, should.BeTrue)

	_, err = ParseBuildspec("85/13277")
	assert.That(t, err != nil, should.BeTrue)
}

func TestReleaseBranches(t *testing.T) {
	branches := []string{
		"release-R89-13729.B",
		"stabilize-13851.B",
		"release-R90-13816.B",
		"stabilize-13856.B",
		"release-R91-13904.B",
		"stabilize-13895.B",
	}

	branches, err := releaseBranches(branches, 90)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, branches[0], should.Equal("release-R90-13816.B"))
	assert.That(t, branches[1], should.Equal("release-R91-13904.B"))
}

func TestNonReleaseBranches(t *testing.T) {
	branches := []string{
		"release-R89-13729.B",
		"stabilize-13851.B",
		"release-R90-13816.B",
		"stabilize-13856.B",
		"release-R91-13904.B",
		"stabilize-13895.B",
		"firmware-eve-campfire-9584.131.B",
		"factory-rammus-11289.B",
	}

	branches = nonReleaseBranches(branches, 13816)
	assert.StringArrsEqual(t, branches, []string{
		"stabilize-13851.B",
		"stabilize-13856.B",
		"stabilize-13895.B",
	})
}

var fakeGitData = `
	origin/release-R89-13729.B
	origin/release-R90-13816.B
	origin/release-R91-13904.B
	origin/stabilize-atlas-11022.B
	origin/stabilize-13851.B
	origin/stabilize-13856.B
	origin/stabilize-13895.B
	origin/firmware-eve-campfire-9584.131.B
	origin/factory-rammus-11289.B
`

func TestBranchesFromMilestone(t *testing.T) {
	fakeGitRepo := "test_data/manifest-internal"

	git.CommandRunnerImpl = &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "fetch", "--all"},
			},
			{
				ExpectedDir: fakeGitRepo,
				ExpectedCmd: []string{"git", "branch", "-r"},
				Stdout:      fakeGitData,
			},
		},
	}

	branches, err := BranchesFromMilestone("test_data", 90)
	assert.That(t, err, should.ErrLike(nil))
	assert.StringArrsEqual(t, branches, []string{
		"release-R90-13816.B",
		"release-R91-13904.B",
		"stabilize-13851.B",
		"stabilize-13856.B",
		"stabilize-13895.B",
	})
}
