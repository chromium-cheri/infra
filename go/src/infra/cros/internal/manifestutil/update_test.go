// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//go:build linux
// +build linux

package manifestutil

import (
	"io/ioutil"
	"testing"

	"infra/cros/internal/osutils"
	"infra/cros/internal/repo"
)

func TestGetSetDelAttr(t *testing.T) {
	tag := `<default foo="123" bar="456" baz="789" />`

	assert.That(t, getAttr(tag, should.Equal("foo"), "123"))
	assert.That(t, getAttr(tag, should.Equal("bar"), "456"))
	assert.That(t, getAttr(tag, should.Equal("baz"), "789"))

	assert.That(t, setAttr(tag, should.Equal("foo", "000"), `<default foo="000" bar="456" baz="789" />`))
	assert.That(t, setAttr(tag, should.Equal("bar", "000"), `<default foo="123" bar="000" baz="789" />`))
	assert.That(t, setAttr(tag, should.Equal("baz", "000"), `<default foo="123" bar="456" baz="000" />`))

	assert.That(t, delAttr(tag, should.Equal("foo"), `<default bar="456" baz="789" />`))
	assert.That(t, delAttr(tag, should.Equal("bar"), `<default foo="123" baz="789" />`))
	assert.That(t, delAttr(tag, should.Equal("baz"), `<default foo="123" bar="456" />`))
}

func TestUpdateManifestElements(t *testing.T) {
	input, err := ioutil.ReadFile("test_data/update/pre.xml")
	assert.That(t, err, should.ErrLike(nil))

	referenceManifest := &repo.Manifest{
		Default: repo.Default{
			RemoteName: "chromeos1",
			Revision:   "456",
		},
		Remotes: []repo.Remote{
			{
				Name:  "chromium",
				Alias: "chromeos1",
				Fetch: "https://chromium.org/remote",
			},
		},
		Projects: []repo.Project{
			{
				Name:       "baz",
				Path:       "baz/",
				RemoteName: "chromium1",
			},
			{
				Name:       "buz1",
				Path:       "buz/",
				RemoteName: "google",
			},
		},
	}

	got, err := UpdateManifestElements(referenceManifest, input)
	assert.That(t, err, should.ErrLike(nil))

	expected, err := ioutil.ReadFile("test_data/update/post.xml")
	assert.That(t, err, should.ErrLike(nil))
	if string(got) != string(expected) {
		t.Fatalf("mismatch on UpdateManifestElements(...)\ngot:%v\n\nexpected:%v\n\n", string(got), string(expected))
	}
}

func TestUpdateManifestElementsInFile(t *testing.T) {
	tmpFile, cleanup, err := osutils.CreateTmpCopy("test_data/update/pre.xml")
	assert.That(t, err, should.ErrLike(nil))
	defer cleanup()

	referenceManifest := &repo.Manifest{
		Default: repo.Default{
			RemoteName: "chromeos1",
			Revision:   "456",
		},
		Remotes: []repo.Remote{
			{
				Name:  "chromium",
				Alias: "chromeos1",
				Fetch: "https://chromium.org/remote",
			},
		},
		Projects: []repo.Project{
			{
				Name:       "baz",
				Path:       "baz/",
				RemoteName: "chromium1",
			},
			{
				Name:       "buz1",
				Path:       "buz/",
				RemoteName: "google",
			},
		},
	}

	changed, err := UpdateManifestElementsInFile(tmpFile, referenceManifest)
	assert.That(t, err, should.ErrLike(nil))
	assert.That(t, changed, should.BeTrue)

	expected, err := ioutil.ReadFile("test_data/update/post.xml")
	assert.That(t, err, should.ErrLike(nil))

	got, err := ioutil.ReadFile(tmpFile)
	assert.That(t, err, should.ErrLike(nil))

	if string(got) != string(expected) {
		t.Fatalf("mismatch on UpdateManifestElementsInFile(...)\ngot:%v\n\nexpected:%v\n\n", string(got), string(expected))
	}
}

func TestUpdateManifestElements_extraneous(t *testing.T) {
	input, err := ioutil.ReadFile("test_data/update/pre.xml")
	assert.That(t, err, should.ErrLike(nil))

	referenceManifest := &repo.Manifest{
		Remotes: []repo.Remote{
			{
				Name: "extraneous",
			},
		},
	}

	_, err = UpdateManifestElements(referenceManifest, input)
	assert.That(t, err, should.ErrLike("contained remote(s)"))

	referenceManifest = &repo.Manifest{
		Projects: []repo.Project{
			{
				Path: "extraneous/",
			},
		},
	}

	_, err = UpdateManifestElements(referenceManifest, input)
	assert.That(t, err, should.ErrLike("contained project(s)"))

	input, err = ioutil.ReadFile("test_data/update/no_default.xml")
	assert.That(t, err, should.ErrLike(nil))
	referenceManifest = &repo.Manifest{
		Default: repo.Default{
			RemoteName: "foo",
			Revision:   "bar",
		},
	}

	_, err = UpdateManifestElements(referenceManifest, input)
	assert.That(t, err, should.ErrLike("contained default"))
}

func TestUpdateManifestElementsStrict(t *testing.T) {
	input, err := ioutil.ReadFile("test_data/update/pre.xml")
	assert.That(t, err, should.ErrLike(nil))

	referenceManifest := &repo.Manifest{
		Default: repo.Default{
			RemoteName: "chromeos1",
			Revision:   "456",
		},
		Remotes: []repo.Remote{
			{
				Name:  "chromium",
				Alias: "chromeos1",
				Fetch: "https://chromium.org/remote",
			},
		},
		Projects: []repo.Project{
			{
				Name:       "baz",
				Path:       "baz/",
				RemoteName: "chromium1",
			},
			{
				Name:       "buz1",
				Path:       "buz/",
				RemoteName: "google",
			},
		},
	}

	got, err := UpdateManifestElementsStrict(referenceManifest, input)
	assert.That(t, err, should.ErrLike(nil))

	expected, err := ioutil.ReadFile("test_data/update/post_strict.xml")
	assert.That(t, err, should.ErrLike(nil))
	if string(got) != string(expected) {
		t.Fatalf("mismatch on UpdateManifestElementsStrict(...)\ngot:%v\n\nexpected:%v\n\n", string(got), string(expected))
	}
}
