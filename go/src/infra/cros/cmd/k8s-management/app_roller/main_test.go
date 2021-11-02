// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/jdxcode/netrc"
	"gopkg.in/yaml.v2"
)

type fakeRepo struct {
	name string
	tags []string
}

func (r *fakeRepo) allTagsOnImage(_ authn.Authenticator, tag string) ([]string, error) {
	return r.tags, nil
}

func (r *fakeRepo) String() string { return r.name }

type fakeSrcServer struct {
	resp string
}

func (s *fakeSrcServer) download(string, *netrc.Netrc) (string, error) {
	return s.resp, nil
}

func TestRolloutApp(t *testing.T) {
	a := app{
		Name:   "my-app",
		Source: "fake-path",
		Images: []image{
			{
				Name:                "image1",
				repoObj:             &fakeRepo{"fake.io/image1", []string{"tag1", latestOfficial, "official-100", "tag2"}},
				officialTagRegexObj: regexp.MustCompile(`^official-\d+$`),
			},
			{
				Name:                "image2",
				repoObj:             &fakeRepo{"fake.io/image2", []string{"random-tag", "canary", "TAG-22"}},
				officialTagRegexObj: regexp.MustCompile(`^TAG-\d+$`),
				Tag:                 "canary",
			},
		},
	}

	tpl := `---
images:
- image: {{.image1}}
  name: foo
- image: {{.image2}}
  name: bar
`
	got, err := a.genAppYaml(nil, tpl)
	if err != nil {
		t.Errorf("RolloutApp() failed: %s", err)
	}
	want := `---
images:
- image: fake.io/image1:official-100
  name: foo
- image: fake.io/image2:TAG-22
  name: bar
`

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("RolloutApp() mismatch (-want, +got):\n%s", diff)
	}
}

func TestRolloutAppErrors(t *testing.T) {
	var a app
	y := []byte(`---
name: app with incomplete tag regex
images:
- name: image1
  official_tag_regex: official-\d+
`)
	if err := yaml.Unmarshal(y, &a); err != nil {
		t.Fatalf("RolloutApp() failed: %s", err)
	}
	a.Images[0].repoObj = &fakeRepo{"fake", []string{latestOfficial, "bad-official-100"}}

	if _, err := a.genAppYaml(nil, ""); err == nil {
		t.Errorf("RolloutApp() succeeded with %q, want error", a)
	}
}
