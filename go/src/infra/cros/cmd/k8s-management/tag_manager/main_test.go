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
		name     string
		want     result
		tagsList [][]string // In the order of youngest -> oldest.
	}{
		{
			name:     "add: no images eligible",
			want:     result{},
			tagsList: [][]string{{"tag1"}, {"tag2", "tag2-0"}, {"tag3"}},
		},
		{
			name:     "add: target is the youngest",
			want:     result{CalledFunc: "Tag", Args: []string{latestOfficial, "official-1"}},
			tagsList: [][]string{{"official-1", "tag1"}, {"tag2"}, {"tag3", "official-4"}},
		},
		{
			name:     "add: target is not the youngest",
			want:     result{CalledFunc: "Tag", Args: []string{latestOfficial, "official-9"}},
			tagsList: [][]string{{"tag1"}, {"tag2", "official-9"}, {"tag3", "official-1"}, {"tag4"}},
		},
		{
			name:     "move: forward to youngest official",
			want:     result{CalledFunc: "Tag", Args: []string{latestOfficial, "official-3"}},
			tagsList: [][]string{{"tag1"}, {"official-3"}, {"tag2"}, {"official-4", latestOfficial}, {"tag4"}},
		},
		{
			name:     "move: backward when original image was downgraded",
			want:     result{CalledFunc: "Tag", Args: []string{latestOfficial, "official-9"}},
			tagsList: [][]string{{"official-1-bad", latestOfficial}, {"official-2-bad"}, {"official-9"}},
		},
		{
			name:     "remove: no images eligible",
			want:     result{},
			tagsList: [][]string{{"tag1", latestOfficial}, {"tag2"}, {"tag3"}},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ch := make(chan result, 1) // At most one result will be written.
			r := &fakeRepo{tagsList: tc.tagsList, resultC: ch}

			c := newAppConfig(`^official-\d{1,2}$`, latestOfficialPolicy)
			err := c.apply(r)
			if err != nil {
				t.Fatalf("apply() failed: %s", err)
			}
			close(ch)
			got := <-ch
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("AppConfig(%q)(latest tag only) mismatch: (-want, +got):\n%s", r.Name(), diff)
			}
		})
	}
}

func TestAppConfigCanaryAndProd(t *testing.T) {
	tests := []struct {
		name     string
		want     []result
		tagsList [][]string // In the order of youngest -> oldest.
	}{
		{
			name:     "add: no eligible images",
			want:     nil,
			tagsList: [][]string{{"tag1"}, {"tag2"}},
		},
		{
			name: "add: both on the youngest official",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-2"}},
				{CalledFunc: "Tag", Args: []string{canary, "official-2"}},
				{CalledFunc: "Tag", Args: []string{prod, "official-2"}},
			},
			tagsList: [][]string{{"tag1"}, {"official-2"}, {"official-1"}},
		},
		{
			name: "move: no need to move (1)",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-2"}},
			},
			tagsList: [][]string{
				{"tag1"}, {"tag2"}, {"official-2", prod, canary}, {"tag3"}, {"official-1"},
			},
		},
		{
			name: "move: no need to move (2)",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-3"}},
			},
			tagsList: [][]string{
				{"official-3", canary}, {"tag1"}, {"tag2"}, {"official-2", prod}, {"tag3"}, {"official-1"},
			},
		},
		{
			name: "move: roll out a new canary; prod stays",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-3"}},
				{CalledFunc: "Tag", Args: []string{canary, "official-3"}},
			},
			tagsList: [][]string{
				{"tag1"}, {"official-3"}, {"tag2"}, {"tag3"}, {"official-2", prod, canary}, {"official-1"},
			},
		},
		{
			name: "move: roll back canary",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-2"}},
				{CalledFunc: "Tag", Args: []string{canary, "official-2"}},
			},
			tagsList: [][]string{
				{"official-3-bad", canary}, {"tag1"}, {"tag2"}, {"official-2", prod}, {"tag3"}, {"official-1"},
			},
		},
		{
			name: "move: roll back prod",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-3"}},
				{CalledFunc: "Tag", Args: []string{prod, "official-1"}},
			},
			tagsList: [][]string{
				{"official-3", canary}, {"tag1"}, {"tag2"}, {"official-2-bad", prod}, {"tag3"}, {"official-1"},
			},
		},
		{
			name: "move: roll back both",
			want: []result{
				{CalledFunc: "Tag", Args: []string{latestOfficial, "official-1"}},
				{CalledFunc: "Tag", Args: []string{canary, "official-1"}},
				{CalledFunc: "Tag", Args: []string{prod, "official-1"}},
			},
			tagsList: [][]string{
				{"official-3-bad", canary}, {"tag1"}, {"tag2"}, {"official-2-bad", prod}, {"tag3"}, {"official-1"},
			},
		},
		{
			name: "remove tags",
			want: []result{
				{CalledFunc: "Untag", Args: []string{canary}},
				{CalledFunc: "Untag", Args: []string{prod}},
			},
			tagsList: [][]string{
				{"official-3-bad", latestOfficial, canary}, {"tag1"}, {"tag2"}, {"official-2-bad", prod}, {"tag3"},
			},
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			ch := make(chan result, 3) // There are at most 3 results.
			r := &fakeRepo{tagsList: tc.tagsList, resultC: ch}
			c := newAppConfig(`^official-\d{1,2}$`, latestOfficialPolicy, canaryMaxDistancePolicy, prodMaxDistancePolicy)
			err := c.apply(r)
			if err != nil {
				t.Fatalf("apply() failed: %s", err)
			}
			close(ch)
			var got []result
			for r := range ch {
				got = append(got, r)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("AppConfig(%q)(canary and prod) mismatch: (-want, +got):\n%s", r.Name(), diff)
			}
		})
	}
}

type fakeRepo struct {
	tagsList [][]string
	resultC  chan result
}

type result struct {
	CalledFunc string
	Args       []string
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

func (f *fakeRepo) Tag(_ context.Context, tag, newTag string) error {
	f.resultC <- result{
		CalledFunc: "Tag",
		Args:       []string{tag, newTag},
	}
	return nil
}
func (f *fakeRepo) Untag(_ context.Context, tag string) error {
	f.resultC <- result{
		CalledFunc: "Untag",
		Args:       []string{tag},
	}
	return nil
}

func (f *fakeRepo) Name() string { return "fake/repo" }
