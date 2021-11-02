// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-containerregistry/pkg/v1/google"
	"github.com/google/uuid"
)

func TestAppConfigLatestTagOnly(t *testing.T) {
	tests := []struct {
		name, want string
		tagsList   [][]string // In order of youngest -> oldest.
	}{
		{
			name:     "add: no images eligible",
			want:     "",
			tagsList: [][]string{{"tag1"}, {"tag2", "tag2-0"}, {"tag3"}},
		},
		{
			name:     "add: target is the youngest",
			want:     "official-1",
			tagsList: [][]string{{"official-1", "tag1"}, {"tag2"}, {"tag3", "official-4"}},
		},
		{
			name:     "add: target is not the youngest",
			want:     "official-9",
			tagsList: [][]string{{"tag1"}, {"tag2", "official-9"}, {"tag3", "official-1"}, {"tag4"}},
		},
		{
			name:     "move: forward to youngest official",
			want:     "official-3",
			tagsList: [][]string{{"tag1"}, {"official-3"}, {"tag2"}, {"official-4", latestOfficial}, {"tag4"}},
		},
		{
			name:     "move: backward when original image was downgraded",
			want:     "official-9",
			tagsList: [][]string{{"official-1-bad", latestOfficial}, {"official-2-bad"}, {"official-9"}},
		},
		{
			name:     "remove: no images eligible",
			want:     "",
			tagsList: [][]string{{"tag1", latestOfficial}, {"tag2"}, {"tag3"}},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			r := &fakeRepo{tc.tagsList}

			c := newAppConfig(`^official-\d{1,2}$`)
			err := c.apply(context.Background(), r)
			if err != nil {
				t.Fatalf("apply() failed: %s", err)
			}
			want := []*reservedTag{
				{
					name:   latestOfficial,
					target: tc.want,
				},
			}
			if diff := cmp.Diff(want, c.reservedTags, cmpOpt); diff != "" {
				t.Errorf("AppConfig(%q)(latest tag only) mismatch: (-want, +got):\n%s", r, diff)
			}
		})
	}
}

func TestAppConfigCanaryAndProd(t *testing.T) {
	tests := []struct {
		name, wantCanary, wantProd string
		tagsList                   [][]string // In order of youngest -> oldest.
	}{
		{
			name:       "add: no eligible images",
			wantCanary: "",
			wantProd:   "",
			tagsList:   [][]string{{"tag1"}, {"tag2"}},
		},
		{
			name:       "add: both on the youngest official",
			wantCanary: "official-2",
			wantProd:   "official-2",
			tagsList:   [][]string{{"tag1"}, {"official-2"}, {"official-1"}},
		},
		{
			name:       "move: no need to move (1)",
			wantCanary: "official-2",
			wantProd:   "official-2",
			tagsList: [][]string{
				{"tag1"}, {"tag2"}, {"official-2", "prod", "canary"}, {"tag3"}, {"official-1"},
			},
		},
		{
			name:       "move: no need to move (2)",
			wantCanary: "official-3",
			wantProd:   "official-2",
			tagsList: [][]string{
				{"official-3", "canary"}, {"tag1"}, {"tag2"}, {"official-2", "prod"}, {"tag3"}, {"official-1"},
			},
		},
		{
			name:       "move: roll out a new canary; prod stays",
			wantCanary: "official-3",
			wantProd:   "official-2",
			tagsList: [][]string{
				{"tag1"}, {"official-3"}, {"tag2"}, {"tag3"}, {"official-2", "prod", "canary"}, {"official-1"},
			},
		},
		{
			name:       "move: roll back canary",
			wantCanary: "official-2",
			wantProd:   "official-2",
			tagsList: [][]string{
				{"official-3-bad", "canary"}, {"tag1"}, {"tag2"}, {"official-2", "prod"}, {"tag3"}, {"official-1"},
			},
		},
		{
			name:       "move: roll back prod",
			wantCanary: "official-3",
			wantProd:   "official-1",
			tagsList: [][]string{
				{"official-3", "canary"}, {"tag1"}, {"tag2"}, {"official-2-bad", "prod"}, {"tag3"}, {"official-1"},
			},
		},
		{
			name:       "move: roll back both",
			wantCanary: "official-1",
			wantProd:   "official-1",
			tagsList: [][]string{
				{"official-3-bad", "canary"}, {"tag1"}, {"tag2"}, {"official-2-bad", "prod"}, {"tag3"}, {"official-1"},
			},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			r := &fakeRepo{tc.tagsList}
			c := newAppConfig(`^official-\d{1,2}$`, newCanary(), newProd())
			err := c.apply(context.Background(), r)
			if err != nil {
				t.Fatalf("apply() failed: %s", err)
			}
			want := []*reservedTag{
				{
					name:   latestOfficial,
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
				t.Errorf("AppConfig(%q)(canary and prod) mismatch: (-want, +got):\n%s", r, diff)
			}
		})
	}
}

func TestAppConfigCompleteRegex(t *testing.T) {
	t.Parallel()

	r := &fakeRepo{[][]string{{"bad-tag1"}, {"tag2-bad"}, {"bad-tag3-bad"}, {"tag4"}}}
	c := newAppConfig(`tag\d+`)
	err := c.apply(context.Background(), r)
	if err != nil {
		t.Fatalf("apply() failed: %s", err)
	}
	want := []*reservedTag{
		{
			name:   latestOfficial,
			target: "tag4",
		},
	}
	if diff := cmp.Diff(want, c.reservedTags, cmpOpt); diff != "" {
		t.Errorf("AppConfig(%q)(complete regex) mismatch: (-want, +got):\n%s", r, diff)
	}
}

func TestAppConfigErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tagsList [][]string // In order of youngest -> oldest.
	}{
		{
			name:     "empty images",
			tagsList: [][]string{},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := &fakeRepo{tc.tagsList}
			c := newAppConfig(`^official-\d{1,2}$`)
			if err := c.apply(context.Background(), r); err == nil {
				t.Errorf("apply(%q) succeeded, want error", tc.name)
			}
		})
	}
}

var cmpOpt = cmp.Comparer(func(x, y *reservedTag) bool {
	return x.name == y.name && x.target == y.target
})

type fakeRepo struct {
	tagsList [][]string
}

func (f *fakeRepo) List(context.Context) (*google.Tags, error) {
	return &google.Tags{Manifests: f.genManifests()}, nil
}

func (f *fakeRepo) genManifests() map[string]google.ManifestInfo {
	baseTime := time.Date(2021, time.May, 1, 0, 0, 0, 0, time.UTC)
	mm := map[string]google.ManifestInfo{}
	for i, ts := range f.tagsList {
		mm[uuid.New().String()] = google.ManifestInfo{
			Created: baseTime.Add(time.Duration(-i) * time.Second),
			Tags:    ts,
		}
	}
	return mm
}

func (f *fakeRepo) Tag(context.Context, string, string) error { return nil }
func (f *fakeRepo) Untag(context.Context, string) error       { return nil }

func (f *fakeRepo) Name() string   { return "fake/repo" }
func (f *fakeRepo) String() string { return "fake/repo" }
