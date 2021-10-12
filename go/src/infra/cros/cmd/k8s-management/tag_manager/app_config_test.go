// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/v1/google"
	"github.com/google/uuid"
)

type fakeImageRepo struct {
	tagsList [][]string
}

func (f *fakeImageRepo) List(ctx context.Context) (*google.Tags, error) {
	return &google.Tags{Manifests: f.genGoogleTags()}, nil
}

func (f *fakeImageRepo) genGoogleTags() map[string]google.ManifestInfo {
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

func (f *fakeImageRepo) TagRemote(context.Context, string, string) error { return nil }
func (f *fakeImageRepo) UntagRemote(context.Context, string) error       { return nil }

func (f *fakeImageRepo) String() string { return "fake/repo" }

func TestAppConfig_errors(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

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
			r := &fakeImageRepo{tagsList: tc.tagsList}
			a, err := NewAppConfig(ctx, r, `^official-\d{1,2}$`)
			if err != nil {
				t.Fatalf("NewAppConfig() error: %s", err)
			}
			if err := a.Apply(ctx); err == nil {
				t.Errorf("Apply() succeeded with %q, want error", tc.name)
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

			r := &fakeImageRepo{tagsList: tc.tagsList}

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			a, err := NewAppConfig(ctx, r, `^official-\d{1,2}$`)
			if err != nil {
				t.Fatalf("NewAppConfig() error: %s", err)
			}
			if err := a.Apply(ctx); err != nil {
				t.Errorf("Apply() err: %s", err)
			}
			got, ok := a.reservedTags.Get(latestOfficial)
			if !ok {
				t.Fatalf("TestAppConfig: data inconsistency: %q has no tag %q", a, latestOfficial)
			}
			if got != tc.want {
				t.Errorf("TestAppConfig: failed to apply %q: want %q, got %q", latestOfficial, tc.want, got)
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
			"add: both on the youngest official for the 1st appy",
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
			//t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			r := &fakeImageRepo{tagsList: tc.tagsList}

			a, err := NewAppConfig(ctx, r, `^official-\d{1,2}$`, canary, prod)
			if err != nil {
				t.Fatalf("NewAppConfig() error: %s", err)
			}
			if err := a.Apply(ctx); err != nil {
				t.Errorf("Apply() err: %s", err)
			}
			got, ok := a.reservedTags.Get(prod)
			if !ok {
				t.Fatalf("TestAppConfig: data inconsistency: %q has no tag %q", a, prod)
			}
			if got != tc.wantProd {
				t.Errorf("TestAppConfig: failed to apply %q: want %q, got %q", prod, tc.wantProd, got)
			}
			got, ok = a.reservedTags.Get(canary)
			if !ok {
				t.Fatalf("TestAppConfig: data inconsistency: %q has no tag %q", a, canary)
			}
			if got != tc.wantCanary {
				t.Errorf("TestAppConfig: failed to apply %q: want %q, got %q", canary, tc.wantCanary, got)
			}
		})
	}
}
