// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-containerregistry/pkg/v1/google"
	"github.com/google/uuid"
)

func genManifests(tagsList [][]string) map[string]google.ManifestInfo {
	baseTime := time.Date(2021, time.May, 1, 0, 0, 0, 0, time.UTC)
	mm := map[string]google.ManifestInfo{}
	for i, ts := range tagsList {
		mm[uuid.New().String()] = google.ManifestInfo{
			Created: baseTime.Add(time.Duration(-i) * time.Second),
			Tags:    ts,
		}
	}
	return mm
}

func TestAppConfig_errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tagsList [][]string // In order of youngest -> oldest.
	}{
		{
			"empty images",
			[][]string{},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			img := newImageList("fake", genManifests(tc.tagsList))
			c := newAppConfig(`^official-\d{1,2}$`)
			if err := c.apply(img); err == nil {
				t.Errorf("apply() succeeded with %q, want error", tc.name)
			}
		})
	}
}

func TestAppConfig_latest_tag_only(t *testing.T) {
	tests := []struct {
		name     string
		want     string
		tagsList [][]string // In order of youngest -> oldest.
	}{
		{
			"add: no images eligible",
			"",
			[][]string{{"tag1"}, {"tag2", "tag2-0"}, {"tag3"}},
		},
		{
			"add: target is the youngest",
			"official-1",
			[][]string{{"official-1", "tag1"}, {"tag2"}, {"tag3", "official-4"}},
		},
		{
			"add: target is not the youngest",
			"official-9",
			[][]string{{"tag1"}, {"tag2", "official-9"}, {"tag3", "official-1"}, {"tag4"}},
		},
		{
			"move: forward to youngest official",
			"official-3",
			[][]string{{"tag1"}, {"official-3"}, {"tag2"}, {"official-4", "latest-official"}, {"tag4"}},
		},
		{
			"move: backward when original image was downgraded",
			"official-9",
			[][]string{
				{"official-1-bad", "latest-official"}, {"official-2-bad"}, {"official-9"},
			},
		},
		{
			"remove: no images eligible",
			"",
			[][]string{
				{"tag1", "latest-official"}, {"tag2"}, {"tag3"},
			},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			img := newImageList("fake", genManifests(tc.tagsList))

			c := newAppConfig(`^official-\d{1,2}$`)
			err := c.apply(img)
			if err != nil {
				t.Errorf("apply() err: %s", err)
			}
			want := []*reservedTag{
				{
					name:   "latest-official",
					target: tc.want,
				},
			}
			if diff := cmp.Diff(want, c.reservedTags, cmpOpt); diff != "" {
				t.Errorf("TestAppConfig_latest_tag_only(%q) mismatch: (-want, +got):\n%s", img, diff)
			}
		})
	}
}

func TestAppConfig_canary_and_prod(t *testing.T) {
	tests := []struct {
		name       string
		wantCanary string
		wantProd   string
		tagsList   [][]string // In order of youngest -> oldest.
	}{
		{
			"add: no eligible images",
			"", "",
			[][]string{{"tag1"}, {"tag2"}},
		},
		{
			"add: both on the youngest official",
			"official-2", "official-2",
			[][]string{{"tag1"}, {"official-2"}, {"official-1"}},
		},
		{
			"move: no need to move (1)",
			"official-2", "official-2",
			[][]string{
				{"tag1"}, {"tag2"}, {"official-2", "prod", "canary"}, {"tag3"}, {"official-1"},
			},
		},
		{
			"move: no need to move (2)",
			"official-3", "official-2",
			[][]string{
				{"official-3", "canary"}, {"tag1"}, {"tag2"}, {"official-2", "prod"}, {"tag3"}, {"official-1"},
			},
		},
		{
			"move: roll out a new canary; prod stays",
			"official-3", "official-2",
			[][]string{
				{"tag1"}, {"official-3"}, {"tag2"}, {"tag3"}, {"official-2", "prod", "canary"}, {"official-1"},
			},
		},
		{
			"move: roll back canary",
			"official-2", "official-2",
			[][]string{
				{"official-3-bad", "canary"}, {"tag1"}, {"tag2"}, {"official-2", "prod"}, {"tag3"}, {"official-1"},
			},
		},
		{
			"move: roll back prod",
			"official-3", "official-1",
			[][]string{
				{"official-3", "canary"}, {"tag1"}, {"tag2"}, {"official-2-bad", "prod"}, {"tag3"}, {"official-1"},
			},
		},
		{
			"move: roll back both",
			"official-1", "official-1",
			[][]string{
				{"official-3-bad", "canary"}, {"tag1"}, {"tag2"}, {"official-2-bad", "prod"}, {"tag3"}, {"official-1"},
			},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			img := newImageList("fake", genManifests(tc.tagsList))
			c := newAppConfig(`^official-\d{1,2}$`, canary, prod)
			err := c.apply(img)
			if err != nil {
				t.Errorf("apply() err: %s", err)
			}
			want := []*reservedTag{
				{
					name:   "latest-official",
					target: tc.wantCanary,
				},
				{
					name:   "canary",
					target: tc.wantCanary,
				},
				{
					name:   "prod",
					target: tc.wantProd,
				},
			}
			if diff := cmp.Diff(want, c.reservedTags, cmpOpt); diff != "" {
				t.Errorf("TestAppConfig_canary_and_prod(%q) mismatch: (-want, +got):\n%s", img, diff)
			}
		})
	}
}

var cmpOpt = cmp.Comparer(func(x, y *reservedTag) bool {
	return x.name == y.name && x.target == y.target
})
