// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
// +build linux

package main

import (
	"fmt"
	"infra/cros/internal/assert"
	"infra/cros/internal/repo"
	rh "infra/cros/internal/repoharness"
	"testing"
)

const (
	referenceManifestXML = `<?xml version="1.0" encoding="UTF-8"?>
<manifest>
  <default remote="chromeos" revision="123"/>
  <remote fetch="https://chromium.org/remote" name="chromeos" />

  <project name="foo" path="foo/" revision="%[1]s" />
  <project name="baz" path="bar/" revision="%[1]s" />
</manifest>
`

	localManifestXML = `<?xml version="1.0" encoding="UTF-8"?>
<manifest>
  <!-- LOCAL MANIFEST -->
  <default remote="chromeos" revision="123"/>
  <remote fetch="https://chromium.org/remote" name="chromeos" />

  <project name="foo" path="foo/" revision="main" />
</manifest>
`
)

func TestBranchLocalManifests(t *testing.T) {
	config := &rh.Config{
		Manifest: repo.Manifest{
			Default: repo.Default{
				RemoteName: "cros",
			},
			Remotes: []repo.Remote{
				{Name: "cros"},
			},
			Projects: []repo.Project{
				{Path: "manifest-internal/", Name: "manifest-internal"},
				{Path: "foo/", Name: "foo"},
			},
		},
	}
	harness := &rh.RepoHarness{}
	err := harness.Initialize(config)
	assert.NilError(t, err)
	//defer harness.Teardown()
	fmt.Printf("%s", harness.HarnessRoot())

	remoteManifestProject := rh.GetRemoteProject(config.Manifest.Projects[0])
	remoteFooProject := rh.GetRemoteProject(config.Manifest.Projects[1])
	branches := []string{
		"main",
		"release-R89-13729.B",
		"release-R90-13816.B",
		"release-R91-13904.B",
		"stabilize-13851.B",
	}
	for _, branch := range branches {
		// Create appropriate branches and files in our sentinel repository,
		// manifest-internal.
		if branch != "main" {
			assert.NilError(t, harness.CreateRemoteRef(remoteManifestProject, branch, ""))
		}
		referenceManifest := rh.File{
			Name:     "default.xml",
			Contents: []byte(fmt.Sprintf(referenceManifestXML, branch)),
		}
		_, err := harness.AddFile(remoteManifestProject, branch, referenceManifest)
		assert.NilError(t, err)

		// Create corresponding branches in project directories.
		if branch != "main" {
			assert.NilError(t, harness.CreateRemoteRef(remoteFooProject, branch, ""))
		}
		// Create local_manifest.xml files in appropriate branches.
		localManifest := rh.File{
			Name:     "local_manifest.xml",
			Contents: []byte(localManifestXML),
		}
		_, err = harness.AddFile(remoteFooProject, branch, localManifest)
		assert.NilError(t, err)
	}

	assert.NilError(t, BranchLocalManifests(harness.HarnessRoot(), []string{"foo/"}, 90))

}
