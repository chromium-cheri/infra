// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//go:build linux
// +build linux

package repoharness

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"infra/cros/internal/cmd"
	"infra/cros/internal/git"
	"infra/cros/internal/repo"
	"infra/cros/internal/util"
)

var simpleHarnessConfig = Config{
	Manifest: repo.Manifest{
		Remotes: []repo.Remote{
			{Name: "cros"},
			{Name: "cros-internal"},
		},
		Default: repo.Default{
			RemoteName: "cros",
			Revision:   "refs/heads/main",
		},
		Projects: []repo.Project{
			{Path: "foo1/", Name: "foo", Revision: "refs/heads/foo1"},
			{Path: "foo2/", Name: "foo", Revision: "refs/heads/foo2"},
			{Path: "bar/", Name: "bar"},
			{Path: "baz/", Name: "baz", RemoteName: "cros-internal"},
			{Path: "manifest/", Name: "manifest"},
		},
	},
}

// Maps project path to files.
var simpleFiles = map[string]([]File){
	"foo1/": []File{
		{Name: "README", Contents: []byte("foo1")},
		{Name: "code/DOCS", Contents: []byte("this is a document in a subdirectory")},
	},
	"foo2/": []File{
		{Name: "ALSO_README", Contents: []byte("foo2")},
	},
	"bar/": []File{
		{Name: "README", Contents: []byte("bar")},
	},
	"baz/": []File{
		{Name: "SECRET", Contents: []byte("internal only")},
	},
}
var multilevelProjectHarnessConfig = Config{
	Manifest: repo.Manifest{
		Remotes: []repo.Remote{
			{Name: "remote"},
		},
		Default: repo.Default{
			RemoteName: "remote",
			Revision:   "refs/heads/main",
		},
		Projects: []repo.Project{
			{Path: "src/foo/bar", Name: "foo/bar"},
		},
	},
}

func testGetRemoteProject(t *testing.T) {
	project := repo.Project{
		Name:       "foo",
		RemoteName: "bar",
		Path:       "baz",
	}
	remoteProject := RemoteProject{
		RemoteName:  "bar",
		ProjectName: "foo",
	}
	assert.That(t, remoteProject, should.Match(GetRemoteProject(project)))
}

func testInitialize(t *testing.T, config *Config) {
	harnessConfig := config
	harness := &RepoHarness{}
	defer harness.Teardown()
	err := harness.Initialize(harnessConfig)
	assert.That(t, err, should.ErrLike(nil))

	// Check that snapshots/ dir was created.
	_, err = os.Stat(filepath.Join(harness.harnessRoot, "snapshots"))
	assert.That(t, err, should.ErrLike(nil))

	// Check that all remotes were created.
	for _, remote := range harnessConfig.Manifest.Remotes {
		_, err := os.Stat(filepath.Join(harness.harnessRoot, remote.Name))
		assert.That(t, err, should.ErrLike(nil))
	}

	// Check that appropraite projects were created and initialized.
	for _, project := range harnessConfig.Manifest.Projects {
		projectPath := filepath.Join(harness.harnessRoot, project.RemoteName, project.Name)
		_, err := os.Stat(projectPath)
		assert.That(t, err, should.ErrLike(nil))
		branches, err := git.MatchBranchName(projectPath, regexp.MustCompile("main"))
		assert.That(t, err, should.ErrLike(nil))
		assert.That(t, util.UnorderedContains(branches, []string{git.NormalizeRef("main")}), should.BeTrue)

		// If project has revision set, check that that branch was create too.
		if project.Revision != "" && project.Revision != "main" {
			revisionBranch := project.Revision
			branches, err := git.MatchBranchName(projectPath, regexp.MustCompile(revisionBranch))
			assert.That(t, err, should.ErrLike(nil))
			assert.That(t, util.UnorderedContains(branches, []string{revisionBranch}), should.BeTrue)
		}
	}
}

func TestInitialize_simple(t *testing.T) {
	t.Parallel()
	testInitialize(t, &simpleHarnessConfig)
}

// Test that a project with a multi-level name (e.g. foo/bar) is properly
// created in the appropriate remote.
func TestInitialize_multilevelProject(t *testing.T) {
	t.Parallel()
	testInitialize(t, &multilevelProjectHarnessConfig)
}

func TestInitialize_badRevision(t *testing.T) {
	t.Parallel()
	harnessConfig := Config{
		Manifest: repo.Manifest{
			Projects: []repo.Project{
				{Name: "foo",
					Revision:   "deadbeef",
					RemoteName: "cros"},
			},
			Remotes: []repo.Remote{
				{Name: "cros"},
			},
		},
	}
	harness := &RepoHarness{}
	defer harness.Teardown()
	assert.That(t, harness.Initialize(&harnessConfig), should.ErrLike("refs/heads"))
}

func TestInitializeNoRemotes(t *testing.T) {
	t.Parallel()
	config := &Config{
		Manifest: repo.Manifest{
			Projects: []repo.Project{
				{Name: "foo", Path: "foo/"},
			},
		},
	}
	harness := &RepoHarness{}
	defer harness.Teardown()
	err := harness.Initialize(config)
	assert.That(t, err, should.ErrLike("remotes"))
}

func TestInitializeDefaultDefault(t *testing.T) {
	t.Parallel()
	config := &Config{
		Manifest: repo.Manifest{
			Remotes: []repo.Remote{
				{Name: "cros"},
			},
		},
	}
	r := &RepoHarness{}
	defer r.Teardown()
	err := r.Initialize(config)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, r.Manifest().Default.RemoteName, should.Equal("cros"))
	assert.That(t, r.Manifest().Default.Revision, should.Equal("refs/heads/main"))
}

func TestCreateRemoteRef(t *testing.T) {
	t.Parallel()
	root, err := ioutil.TempDir("", "create_remote_ref_test")
	defer os.RemoveAll(root)
	assert.That(t, err, should.ErrLike(nil))

	harness := &RepoHarness{
		manifest: repo.Manifest{
			Remotes: []repo.Remote{
				{Name: "cros"},
			},
			Projects: []repo.Project{
				{Path: "foo/", Name: "foo", RemoteName: "cros"},
			},
		},
		harnessRoot: root,
	}
	// Set up remote.
	remotePath := filepath.Join(harness.harnessRoot, harness.manifest.Remotes[0].Name)
	assert.That(t, os.Mkdir(remotePath, dirPerms), should.ErrLike(nil))
	// Set up remote project.
	project := harness.manifest.Projects[0]
	remoteProjectPath := filepath.Join(remotePath, project.Name)
	assert.That(t, os.Mkdir(remoteProjectPath, dirPerms), should.ErrLike(nil))
	assert.That(t, git.Init(remoteProjectPath, false), should.ErrLike(nil))

	// Make initial commit.
	_, err = git.RunGit(remoteProjectPath, []string{"commit", "-m", "init", "--allow-empty"})
	assert.That(t, err, should.ErrLike(nil))
	output, err := git.RunGit(remoteProjectPath, []string{"rev-parse", "HEAD"})
	assert.That(t, err, should.ErrLike(nil))
	commit := strings.TrimSpace(output.Stdout)
	assert.That(t, harness.CreateRemoteRef(GetRemoteProject(project), "ref1", commit), should.ErrLike(nil))
	assert.That(t, harness.CreateRemoteRef(GetRemoteProject(project), "ref2", ""), should.ErrLike(nil))

	output, err = git.RunGit(remoteProjectPath, []string{"show-ref"})
	refs := []string{}
	for _, line := range strings.Split(output.Stdout, "\n") {
		if line == "" {
			continue
		}
		refs = append(refs, strings.Fields(line)[1])
	}
	assert.That(t, util.UnorderedContains(refs, []string{"refs/heads/ref1", "refs/heads/ref2"}), should.BeTrue)

	// Test that an error is thrown if we try to create a remote that already exists.
	assert.That(t, harness.CreateRemoteRef(GetRemoteProject(project), should.ErrLike("ref2", ""), "already exists"))
	assert.That(t, harness.CreateRemoteRefForce(GetRemoteProject(project), "ref2", ""), should.ErrLike(nil))
}

func TestAddFiles_simple(t *testing.T) {
	t.Parallel()
	harnessConfig := simpleHarnessConfig
	harness := &RepoHarness{}
	defer harness.Teardown()
	err := harness.Initialize(&harnessConfig)
	assert.That(t, err, should.ErrLike(nil))

	for _, project := range simpleHarnessConfig.Manifest.Projects {
		files, ok := simpleFiles[project.Path]
		if !ok {
			continue
		}
		_, err := harness.AddFiles(GetRemoteProject(project), "main", files)
		assert.That(t, err, should.ErrLike(nil))
	}

	// Check that all files were added to remotes.
	for projectPath, files := range simpleFiles {
		project, err := harness.manifest.GetProjectByPath(projectPath)
		assert.That(t, err, should.ErrLike(nil))
		tmpDir, err := ioutil.TempDir(harness.harnessRoot, "tmp-clone-dir")

		err = git.Clone(harness.GetRemotePath(GetRemoteProject(*project)), tmpDir)
		// Explicitly checkout main to avoid COIL issues with bots.
		assert.That(t, git.Checkout(tmpDir, "main"), should.ErrLike(nil))

		assert.That(t, err, should.ErrLike(nil))

		for _, file := range files {
			// Check that file exists.
			filePath := filepath.Join(tmpDir, file.Name)
			_, err = os.Stat(filePath)
			assert.That(t, err, should.ErrLike(nil))
			// Check file contents.
			fileContents, err := ioutil.ReadFile(filePath)
			assert.That(t, err, should.ErrLike(nil))
			assert.That(t, file.Contents, should.Match(fileContents))
		}
		os.RemoveAll(tmpDir)
	}
}

// Tests a few specific things:
// Creating a file in a branch other than main
// Creating a nested file (e.g. a/b/c.txt)
func TestAddFile(t *testing.T) {
	t.Parallel()
	harnessConfig := simpleHarnessConfig
	harness := &RepoHarness{}
	defer harness.Teardown()
	assert.That(t, harness.Initialize(&harnessConfig), should.ErrLike(nil))

	project := harness.manifest.Projects[0]

	projectPath := harness.GetRemotePath(GetRemoteProject(project))
	remoteRef := git.RemoteRef{
		Remote: project.RemoteName,
		Ref:    "foo1",
	}
	file := File{Name: "docs/README", Contents: []byte("foo1")}
	_, err := harness.AddFile(GetRemoteProject(project), remoteRef.Ref, file)
	assert.That(t, err, should.ErrLike(nil))

	// Check that file was added to remote.
	tmpDir, err := ioutil.TempDir(harness.harnessRoot, "tmp-clone-dir")

	assert.That(t, git.Init(tmpDir, false), should.ErrLike(nil))
	assert.That(t, git.AddRemote(tmpDir, project.RemoteName, projectPath), should.ErrLike(nil))
	assert.That(t, git.CreateTrackingBranch(tmpDir, "tmp", remoteRef), should.ErrLike(nil))

	// Check that file exists.
	filePath := filepath.Join(tmpDir, file.Name)
	_, err = os.Stat(filePath)
	assert.That(t, err, should.ErrLike(nil))
	// Check file contents.
	fileContents, err := ioutil.ReadFile(filePath)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, file.Contents, should.Match(fileContents))
}

func TestProcessSubmitRefs(t *testing.T) {
	harnessConfig := simpleHarnessConfig
	harness := &RepoHarness{}
	defer harness.Teardown()
	err := harness.Initialize(&harnessConfig)
	assert.That(t, err, should.ErrLike(nil))

	workingManifest := harness.Manifest()

	// Add the manifest file to the appropriate repository so that we can
	// create a local checkout.
	manifestProject, err := workingManifest.GetProjectByName("manifest")
	assert.That(t, err, should.ErrLike(nil))
	manifestBytes, err := workingManifest.ToBytes()
	assert.That(t, err, should.ErrLike(nil))
	manifestFile := File{Name: "default.xml", Contents: manifestBytes}
	_, err = harness.AddFile(GetRemoteProject(*manifestProject), "main", manifestFile)
	assert.That(t, err, should.ErrLike(nil))

	// Create local checkout.
	checkout, err := harness.Checkout(GetRemoteProject(*manifestProject), "main", "default.xml")
	assert.That(t, err, should.ErrLike(nil))

	// Get two different projects, foo and bar.
	projects := []repo.Project{
		workingManifest.Projects[0],
		workingManifest.Projects[2],
	}

	// Create file and push to refs/for/...%submit.
	for _, project := range projects {
		branch := git.StripRefs(project.Revision)

		fileContents := []byte(project.Name)
		localProjectPath := filepath.Join(checkout, project.Path)
		filePath := filepath.Join(localProjectPath, project.Name+".txt")
		ioutil.WriteFile(filePath, fileContents, readWritePerms)

		commit, err := git.CommitAll(localProjectPath, "add files")
		assert.That(t, err, should.ErrLike(nil))
		remoteRef := git.RemoteRef{
			Remote: manifestProject.RemoteName,
			Ref:    "refs/for/" + branch + "%submit",
		}
		assert.That(t, git.PushRef(localProjectPath, commit, remoteRef), should.ErrLike(nil))
	}

	assert.That(t, harness.ProcessSubmitRefs(), should.ErrLike(nil))

	// Check that file is at refs/heads/....
	for _, project := range projects {
		branch := git.StripRefs(project.Revision)
		expected := []byte(project.Name)

		got, err := harness.ReadFile(
			GetRemoteProject(project),
			"refs/heads/"+branch,
			project.Name+".txt")

		assert.That(t, err, should.ErrLike(nil))
		assert.That(t, expected, should.Match(got))
	}
}

func TestCheckout(t *testing.T) {
	harnessConfig := simpleHarnessConfig
	harness := &RepoHarness{}
	defer harness.Teardown()
	assert.That(t, harness.Initialize(&harnessConfig), should.ErrLike(nil))

	// Write manifest file to appropriate ref/path.
	proj, err := harnessConfig.Manifest.GetProjectByName("manifest")
	assert.That(t, err, should.ErrLike(nil))
	manifestProject := GetRemoteProject(*proj)

	manifestData, err := harnessConfig.Manifest.ToBytes()
	assert.That(t, err, should.ErrLike(nil))

	file := File{Name: "default.xml", Contents: manifestData}
	remoteRef := git.RemoteRef{
		Remote: manifestProject.RemoteName,
		Ref:    "main",
	}
	_, err = harness.AddFile(manifestProject, remoteRef.Ref, file)
	assert.That(t, err, should.ErrLike(nil))

	expectedDir := filepath.Join(harness.HarnessRoot(), "my_checkout")
	repo.CommandRunnerImpl = &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			{
				ExpectedDir: expectedDir,
				ExpectedCmdPartial: []string{"init",
					"-u", filepath.Join(harness.HarnessRoot(), "manifest-repo"),
					"-b", "main", "-m", "default.xml"},
			},
			{
				ExpectedDir:        expectedDir,
				ExpectedCmdPartial: []string{"sync"},
			},
		},
	}

	checkout1, err := harness.Checkout(manifestProject, "main", "default.xml")
	assert.That(t, err, should.ErrLike(nil))

	// Make sure that Checkout is idempotent.
	checkout2, err := harness.Checkout(manifestProject, "main", "default.xml")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, checkout1, should.Equal(checkout2))

	// Set command runner back to the real one. Most tests in this package do not mock repo.
	repo.CommandRunnerImpl = cmd.RealCommandRunner{}
}

func TestReadFile(t *testing.T) {
	t.Parallel()
	harnessConfig := simpleHarnessConfig
	harness := &RepoHarness{}
	defer harness.Teardown()
	assert.That(t, harness.Initialize(&harnessConfig), should.ErrLike(nil))
	project := harness.manifest.Projects[0]

	remoteRef := git.RemoteRef{
		Remote: project.RemoteName,
		Ref:    "foo1",
	}
	file := File{Name: "docs/README", Contents: []byte("foo1")}
	_, err := harness.AddFile(GetRemoteProject(project), remoteRef.Ref, file)
	assert.That(t, err, should.ErrLike(nil))

	// Testing ReadFile by assuming correctness of Initialize and AddFile is
	// obviously not ideal, but there's not really a better way to do it
	// without essentially reimplementing AddFile inline.
	contents, err := harness.ReadFile(GetRemoteProject(project), remoteRef.Ref, "docs/README")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, string(contents), should.Equal("foo1"))

	_, err = harness.ReadFile(GetRemoteProject(project), remoteRef.Ref, "docs/MISSING")
	assert.That(t, err != nil, should.BeTrue)
}

func TestTeardown(t *testing.T) {
	t.Parallel()
	// Pretend that harness has been initialized and harness root has been created.
	tmpDir := "harness_root"
	tmpDir, err := ioutil.TempDir("", tmpDir)
	defer os.RemoveAll(tmpDir)

	harness := RepoHarness{
		harnessRoot: tmpDir,
	}
	// Check that harness root exists.
	_, err = os.Stat(tmpDir)
	assert.That(t, err, should.ErrLike(nil))
	// Perform teardown.
	assert.That(t, harness.Teardown(), should.ErrLike(nil))
	_, err = os.Stat(tmpDir)
	// Root no longer exists.
	assert.That(t, os.IsNotExist(err), should.BeTrue)
	assert.That(t, harness.harnessRoot, should.Equal(""))
}

func TestGetRemotePath(t *testing.T) {
	t.Parallel()
	harness := &RepoHarness{
		harnessRoot: "foo/",
	}

	project := simpleHarnessConfig.Manifest.Projects[0]
	expectedPath := filepath.Join(harness.harnessRoot, project.RemoteName, project.Name)
	assert.That(t, harness.GetRemotePath(GetRemoteProject(project)), should.Equal(expectedPath))
}

func TestAssertProjectBranches(t *testing.T) {
	harness := &RepoHarness{
		harnessRoot: "foo",
	}
	project := repo.Project{
		RemoteName: "bar",
		Name:       "baz",
	}
	projectPath := "foo/bar/baz"

	branches := []string{"main", "branch"}
	stdout := ""
	for _, branch := range branches {
		stdout += fmt.Sprintf("aaa refs/heads/%s\n", branch)
	}

	git.CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "show-ref"},
		ExpectedDir: projectPath,
		Stdout:      stdout,
	}

	assert.That(t, harness.AssertProjectBranches(GetRemoteProject(project), branches), should.ErrLike(nil))
	assert.That(t, harness.AssertProjectBranches(GetRemoteProject(project), should.ErrLike([]string{"bad"}), "mismatch"))
	// Also test AssertProjectBranchesMissing
	assert.That(t, harness.AssertProjectBranchesMissing(GetRemoteProject(project), should.ErrLike(branches), "mismatch"))
	assert.That(t, harness.AssertProjectBranchesMissing(GetRemoteProject(project), []string{"bad1", "bad2"}), should.ErrLike(nil))

	// Set command runner back to the real one. Most tests in this package do not mock git.
	git.CommandRunnerImpl = cmd.RealCommandRunner{}
}

func TestAssertProjectBranchesExact(t *testing.T) {
	harness := &RepoHarness{
		harnessRoot: "foo",
	}
	project := repo.Project{
		RemoteName: "bar",
		Name:       "baz",
	}
	projectPath := "foo/bar/baz"

	branches := []string{"main", "branch"}
	stdout := ""
	for _, branch := range branches {
		stdout += fmt.Sprintf("aaa refs/heads/%s\n", branch)
	}

	git.CommandRunnerImpl = cmd.FakeCommandRunner{
		ExpectedCmd: []string{"git", "show-ref"},
		ExpectedDir: projectPath,
		Stdout:      stdout,
	}

	assert.That(t, harness.AssertProjectBranchesExact(GetRemoteProject(project), branches), should.ErrLike(nil))
	assert.That(t, harness.AssertProjectBranchesExact(GetRemoteProject(project), should.ErrLike(append(branches, "extra")), "mismatch"))

	// Set command runner back to the real one. Most tests in this package do not mock git.
	git.CommandRunnerImpl = cmd.RealCommandRunner{}
}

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

func TestSnapshot(t *testing.T) {
	t.Parallel()
	root, err := ioutil.TempDir("", "assert_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(root)
	harness := &RepoHarness{
		harnessRoot: root,
	}
	assert.That(t, os.Mkdir(filepath.Join(harness.harnessRoot, "snapshots"), 0777), should.ErrLike(nil))

	// Create a hierachy of files.
	fooRoot, err := ioutil.TempDir(harness.harnessRoot, "snapshot_test")
	assert.That(t, err, should.ErrLike(nil))
	bazContents := "foo, bar and baz, oh my!"
	createFooBarBaz(t, fooRoot, bazContents)

	// Create snapshot and verify accuracy.
	snapshotDir, err := harness.Snapshot(fooRoot)
	assert.That(t, err, should.ErrLike(nil))
	checkFooBarBaz(t, snapshotDir, bazContents)
}

func TestSnapshotRemotes(t *testing.T) {
	t.Parallel()
	config := simpleHarnessConfig
	r := &RepoHarness{}
	defer r.Teardown()
	err := r.Initialize(&config)
	assert.That(t, err, should.ErrLike(nil))

	assert.That(t, r.SnapshotRemotes(), should.ErrLike(nil))

	// Check that snapshots exist.
	for _, remote := range config.Manifest.Remotes {
		snapshotPath, ok := r.recentRemoteSnapshots[remote.Name]
		assert.That(t, ok, should.BeTrue)
		_, err := os.Stat(snapshotPath)
		assert.That(t, err, should.ErrLike(nil))
	}
}

func TestAssertProjectBranchEqual(t *testing.T) {
	t.Parallel()
	root, err := ioutil.TempDir("", "assert_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(root)
	harness := &RepoHarness{
		harnessRoot: root,
	}

	local, err := ioutil.TempDir(harness.harnessRoot, "")
	assert.That(t, err, should.ErrLike(nil))
	remote, err := ioutil.TempDir(harness.harnessRoot, "")
	assert.That(t, err, should.ErrLike(nil))

	project := repo.Project{
		Name: filepath.Base(local),
	}

	// Initialize remote repo and make a commit.
	assert.That(t, git.Init(remote, false), should.ErrLike(nil))
	// Explicitly checkout main to avoid COIL issues with bots.
	assert.That(t, git.CreateBranch(remote, "main"), should.ErrLike(nil))
	assert.That(t, ioutil.WriteFile(filepath.Join(remote, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	_, err = git.CommitAll(remote, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Clone remote so that we have two identical repos.
	assert.That(t, git.Clone(remote, local), should.ErrLike(nil))

	assert.That(t, harness.AssertProjectBranchEqual(GetRemoteProject(project), "main", remote), should.ErrLike(nil))
	// Now, make commit to local.
	assert.That(t, ioutil.WriteFile(filepath.Join(local, "bar"), []byte("bar"), 0644), should.ErrLike(nil))
	_, err = git.CommitAll(local, "addl commit")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, harness.AssertProjectBranchEqual(GetRemoteProject(project), should.ErrLike("main", remote), "mismatch"))
}

func TestAssertProjectBranchHasAncestor(t *testing.T) {
	t.Parallel()
	root, err := ioutil.TempDir("", "assert_test")
	assert.That(t, err, should.ErrLike(nil))
	defer os.RemoveAll(root)
	harness := &RepoHarness{
		harnessRoot: root,
	}

	local, err := ioutil.TempDir(harness.harnessRoot, "")
	assert.That(t, err, should.ErrLike(nil))
	remote, err := ioutil.TempDir(harness.harnessRoot, "")
	assert.That(t, err, should.ErrLike(nil))

	project := repo.Project{
		Name: filepath.Base(local),
	}

	// Initialize remote repo and make a commit.
	assert.That(t, git.Init(remote, false), should.ErrLike(nil))
	// Explicitly checkout main to avoid COIL issues with bots.
	assert.That(t, git.CreateBranch(remote, "main"), should.ErrLike(nil))
	assert.That(t, ioutil.WriteFile(filepath.Join(remote, "foo"), []byte("foo"), 0644), should.ErrLike(nil))
	_, err = git.CommitAll(remote, "init commit")
	assert.That(t, err, should.ErrLike(nil))
	// Clone remote so that we have two identical repos.
	assert.That(t, git.Clone(remote, local), should.ErrLike(nil))

	assert.That(t, harness.AssertProjectBranchHasAncestor(GetRemoteProject(project), "main", remote, project.Revision), should.ErrLike(nil))

	// Now, make commit to local. We should still be good.
	assert.That(t, ioutil.WriteFile(filepath.Join(local, "bar"), []byte("bar"), 0644), should.ErrLike(nil))
	_, err = git.CommitAll(local, "addl commit")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, harness.AssertProjectBranchHasAncestor(GetRemoteProject(project), "main", remote, project.Revision), should.ErrLike(nil))

	// But if we make a commit to remote, our local repo will no longer descend from it.
	assert.That(t, ioutil.WriteFile(filepath.Join(remote, "baz"), []byte("baz"), 0644), should.ErrLike(nil))
	_, err = git.CommitAll(remote, "addl commit")
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, harness.AssertProjectBranchHasAncestor(GetRemoteProject(project), should.ErrLike("main", remote, project.Revision), "does not descend"))
}
