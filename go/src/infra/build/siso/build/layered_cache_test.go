// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"context"
	"io"
	"testing"

	"infra/build/siso/build/cachestore"
	"infra/build/siso/reapi/digest"
)

const FirstOnly = "firstonly"
const SecondOnly = "secondonly"
const Both = "both"
const Neither = "neither"
const NewlyAdded = "newly_added"

func makeDigest(s string) digest.Digest {
	return digest.FromBytes(s, []byte(s)).Digest()
}

func setContent(ctx context.Context, cache cachestore.CacheStore, s string) error {
	return cache.SetContent(ctx, makeDigest(s), s, []byte(s))
}

func TestLayeredCache(t *testing.T) {
	ctx := context.Background()
	cache := NewLayeredCache()

	first, err := NewLocalCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if setContent(ctx, first, FirstOnly) != nil {
		t.Errorf("Failed to set content firstonly in first cache")
	}
	if setContent(ctx, first, Both) != nil {
		t.Errorf("Failed to set content both in first cache")
	}
	cache.AddLayer(first)

	second, err := NewLocalCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if setContent(ctx, second, SecondOnly) != nil {
		t.Errorf("Failed to set content foo in second cache")
	}
	if setContent(ctx, second, Both) != nil {
		t.Errorf("Failed to set content both in second cache")
	}

	if setContent(ctx, cache, NewlyAdded) != nil {
		t.Errorf("Failed to set content in layered cache")
	}

	cache.AddLayer(second)

	for _, tc := range []struct {
		content        string
		wantHasContent bool
	}{
		{FirstOnly, true},
		{SecondOnly, true},
		{Both, true},
		{Neither, false},
		{NewlyAdded, true},
	} {
		if cache.HasContent(ctx, makeDigest(tc.content)) != tc.wantHasContent {
			t.Errorf("HasContent(%v) = %v, want %v", tc.content, !tc.wantHasContent, tc.wantHasContent)
		}
		if tc.wantHasContent {
			gotContent, err := cache.GetContent(ctx, makeDigest(tc.content), tc.content)
			if err != nil {
				t.Fatal(err)
			}
			if string(gotContent) != tc.content {
				t.Errorf("GetContent(%v) = %v, want %v", tc.content, string(gotContent), tc.content)
			}

			f, err := cache.Source(ctx, makeDigest(tc.content), tc.content).Open(ctx)
			if err != nil {
				t.Fatal(err)
			}
			gotContent, err = io.ReadAll(f)
			if err != nil {
				t.Fatal(err)
			}
			if string(gotContent) != tc.content {
				t.Errorf("io.ReadAll(Source(%v).Open()) = %v, want %v", tc.content, gotContent, tc.content)
			}
		}
	}
}
