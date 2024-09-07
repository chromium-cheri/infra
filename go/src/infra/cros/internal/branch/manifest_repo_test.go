// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package branch

import (
	"encoding/xml"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	"infra/cros/internal/cmd"
	"infra/cros/internal/git"
	"infra/cros/internal/manifestutil"
	"infra/cros/internal/repo"
)

func TestRepairManifest_success(t *testing.T) {
	manifestRepo := &ManifestRepo{
		Project: repo.Project{
			Name: "chromiumos/manifest",
		},
		ProjectCheckout: "foo",
	}
	branchPathMap := map[string]string{
		"foo/":          "branch",
		"src/repohooks": "branch",
	}
	// Variations in attribute order and singleton tags are to test
	// regexp parsing.
	originalManifest := `
	 <?xml version="1.0" encoding="UTF-8"?>
	 <manifest>
	 	<!---Comment 1-->
	 	<default remote="cros" revision="test" />
	 	<remote name="cros" revision="refs/heads/default"></remote>
	 	<remote revision="124" name="remote2" />
	 	<remote name="remote3" revision="125" />

		<project path="src/repohooks" name="chromiumos/repohooks"
			groups="minilayout,firmware,buildtools,labtools,crosvm" />
		<repo-hooks in-project="chromiumos/repohooks" enabled-list="pre-upload" />

	 	<project name="chromiumos/foo" path="foo/" upstream="" />
	 	<project upstream="" name="pinned" revision="456" path="pinned/">
	 		<!---Comment 2-->
	 		<annotation name="branch-mode" value="pin" />
	 	</project>
	 	<project name="tot" path="tot1/">
	 		<annotation name="branch-mode" value="tot" />
	 	</project>
	 	<project name="tot" path="tot2/" revision="refs/heads/tot">
	 		<annotation name="branch-mode" value="tot" />
	 	</project>
	 </manifest>
	`

	c := &Client{}
	err := xml.Unmarshal([]byte(originalManifest), &c.WorkingManifest)
	c.WorkingManifest.ResolveImplicitLinks()

	assert.That(t, err, should.ErrLike(nil))

	// Mock out loadManifestFromFile
	loadManifestFromFileRaw = func(path string) ([]byte, error) {
		return []byte(originalManifest), nil
	}
	git.CommandRunnerImpl = cmd.FakeCommandRunner{
		Stdout: "123 test",
	}

	manifestRaw, err := c.repairManifest(manifestRepo, "fake_path", branchPathMap)
	assert.That(t, err, should.ErrLike(nil))

	manifest := repo.Manifest{}
	assert.That(t, xml.Unmarshal(manifestRaw, &manifest), should.ErrLike(nil))
	// repairManifest deletes revision attr on <default>
	assert.That(t, manifest.Default.Revision, should.Equal(""))
	// repairManifest deletes revision attr on <remote>
	for _, remote := range manifest.Remotes {
		assert.That(t, remote.Revision, should.Equal(""))
	}
	// repairManifest properly sets revision on branched projects.
	assert.That(t, manifest.Projects[0].Revision, should.Equal("refs/heads/branch"))
	assert.That(t, manifest.Projects[1].Revision, should.Equal("refs/heads/branch"))
	// repairManifest properly sets revision on pinned projects.
	assert.That(t, manifest.Projects[2].Revision, should.Equal("123"))
	// repairManifest properly sets revision on ToT projects.
	assert.That(t, manifest.Projects[3].Revision, should.Equal("refs/heads/default"))
	assert.That(t, manifest.Projects[4].Revision, should.Equal("refs/heads/tot"))

	// Check that manifest is otherwise unmodified.
	expectedManifest := `
	 <?xml version="1.0" encoding="UTF-8"?>
	 <manifest>
	 	<!---Comment 1-->
	 	<default remote="cros" />
	 	<remote name="cros"></remote>
	 	<remote name="remote2" />
	 	<remote name="remote3" />

		<project path="src/repohooks" name="chromiumos/repohooks"
			groups="minilayout,firmware,buildtools,labtools,crosvm" revision="refs/heads/branch" />
		<repo-hooks in-project="chromiumos/repohooks" enabled-list="pre-upload" />

	 	<project name="chromiumos/foo" path="foo/" revision="refs/heads/branch" />
	 	<project name="pinned" revision="123" path="pinned/">
	 		<!---Comment 2-->
	 		<annotation name="branch-mode" value="pin" />
	 	</project>
	 	<project name="tot" path="tot1/" revision="refs/heads/default">
	 		<annotation name="branch-mode" value="tot" />
	 	</project>
	 	<project name="tot" path="tot2/" revision="refs/heads/tot">
	 		<annotation name="branch-mode" value="tot" />
	 	</project>
	 </manifest>
	`
	assert.That(t, string(manifestRaw), should.Equal(expectedManifest))
}

func TestRepairManifestsOnDisk(t *testing.T) {
	// Use actual repo implementations
	loadManifestFromFileRaw = manifestutil.LoadManifestFromFileRaw
	loadManifestTree = manifestutil.LoadManifestTreeFromFile

	defaultManifest := repo.Manifest{
		Includes: []repo.Include{
			{Name: "full.xml"},
		},
	}
	officialManifest := repo.Manifest{
		Includes: []repo.Include{
			{Name: "full.xml"},
		},
	}
	fullManifest := repo.Manifest{
		Default: repo.Default{
			RemoteName: "cros",
			Revision:   "refs/heads/main",
		},
		Projects: []repo.Project{
			{Name: "chromiumos/foo", Path: "foo/"},
		},
		Remotes: []repo.Remote{
			{Name: "cros", Revision: "123"},
		},
	}
	expectedFullManifest := repo.Manifest{
		Default: repo.Default{
			RemoteName: "cros",
		},
		Projects: []repo.Project{
			{Name: "chromiumos/foo",
				Path:     "foo/",
				Revision: "refs/heads/newbranch",
			},
		},
		Remotes: []repo.Remote{
			{Name: "cros", Revision: ""},
		},
	}

	tmpDir := "manifestrepotest_tmp_dir"
	tmpDir, err := ioutil.TempDir("", tmpDir)
	defer os.RemoveAll(tmpDir)
	assert.That(t, err, should.ErrLike(nil))

	manifests := make(map[string]*repo.Manifest)
	manifests["default.xml"] = &defaultManifest
	manifests["official.xml"] = &officialManifest
	manifests["full.xml"] = &fullManifest
	manifestPath := make(map[string]string)

	manifestRepo := &ManifestRepo{
		Project: repo.Project{
			Name: tmpDir,
		},
		ProjectCheckout: tmpDir,
	}

	git.CommandRunnerImpl = cmd.FakeCommandRunner{
		Stdout: "123 refs/heads/main",
	}

	// Set up
	for manifestName, manifest := range manifests {
		// Write manifest.
		path := filepath.Join(tmpDir, manifestName)
		manifestPath[manifestName] = path
		assert.That(t, manifest.Write(path), should.ErrLike(nil))
	}

	fooProject := fullManifest.Projects[0]
	branchMap := make(map[string]string)
	branchMap[fooProject.Path] = "newbranch"

	fullManifest.ResolveImplicitLinks()
	c := &Client{
		WorkingManifest: fullManifest,
	}
	err = c.RepairManifestsOnDisk(manifestRepo, branchMap)
	assert.That(t, err, should.ErrLike(nil))
	// Read repaired manifests from disk, check expectations.
	defaultManifestMap, err := manifestutil.LoadManifestTreeFromFile(manifestPath["default.xml"])

	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, expectedFullManifest, should.Match(*defaultManifestMap["full.xml"]))
	assert.That(t, defaultManifest, should.Match(*defaultManifestMap["default.xml"]))

	officialManifestMap, err := manifestutil.LoadManifestTreeFromFile(manifestPath["official.xml"])
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, officialManifest, should.Match(*officialManifestMap["official.xml"]))

	git.CommandRunnerImpl = cmd.RealCommandRunner{}
}
