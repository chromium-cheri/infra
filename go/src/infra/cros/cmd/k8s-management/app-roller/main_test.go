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

func TestResolveImage(t *testing.T) {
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

	got, err := resolveImages(a.Images, nil)
	if err != nil {
		t.Errorf("resolveImages(%v) failed: %s", a, err)
	}
	want := map[string]string{
		"image1": "fake.io/image1:official-100",
		"image2": "fake.io/image2:TAG-22",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("RolloutApp() mismatch (-want, +got):\n%s", diff)
	}
}

func TestResolveImageErrors(t *testing.T) {
	a := app{
		Name:   "my-app",
		Source: "fake-path",
		Images: []image{
			{
				Name:                "image1",
				repoObj:             &fakeRepo{"fake.io/image1", []string{"tag1", latestOfficial, "bad-official-100", "tag2"}},
				officialTagRegexObj: regexp.MustCompile(`^official-\d+$`),
			},
		},
	}

	if _, err := resolveImages(a.Images, nil); err == nil {
		t.Errorf("RolloutApp() succeeded with %q, want error", a)
	}
}
