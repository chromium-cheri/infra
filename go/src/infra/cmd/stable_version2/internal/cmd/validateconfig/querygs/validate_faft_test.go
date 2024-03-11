// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package querygs

import (
	"context"
	"testing"
	"path/filepath"

	"github.com/google/go-cmp/cmp"
)

var validateFaftUseCases = []struct {
	name        string
	in          string
	expectError bool
	want        string
}{
	{
		"happy path - type 1",
		"a-firmware/R10-11.12.13-aaaaaa",
		false,
		"gs://chromeos-image-archive/a-firmware/R10-11.12.13-aaaaaa/test1.tar.bz2",
	},
	{
		"happy path - type 2",
		"firmware-b-12345.B-branch-firmware/R10-11.12.13-aaaaaa/b/",
		false,
		"gs://chromeos-image-archive/firmware-b-12345.B-branch-firmware/R10-11.12.13-aaaaaa/b/test2.tar.bz2",
	},
	{
		"happy path - type 3",
		"firmware-c-12345.B-branch-firmware/R10-11.12.13-aaaaaa/",
		false,
		"gs://chromeos-image-archive/firmware-c-12345.B-branch-firmware/R10-11.12.13-aaaaaa/test3.tar.bz2",
	},
	{
		"has gs in the path - type 1 path",
		"gs://chromeos-image-archive/a-firmware/R10-11.12.13-aaaaaa",
		true,
		"",
	},
	{
		"has gs in the path - type 2 path",
		"gs://chromeos-image-archive/firmware-b-12345.B-branch-firmware/R10-11.12.13-aaaaaa/b/",
		true,
		"",
	},
	{
		"has gs in the path - type 3 path",
		"gs://chromeos-image-archive/firmware-c-12345.B-branch-firmware/R10-11.12.13-aaaaaa/",
		true,
		"",
	},
}

func TestValidateFaft(t *testing.T) {
	t.Parallel()
	for _, uc := range validateFaftUseCases {
		ctx := context.Background()
		uc := uc
		var r Reader
		r.dld = fakeDownloader
		r.exst = fakeExistenceChecker
		got, err := r.validateFaft(ctx, uc.in)
		if uc.expectError && err == nil {
			t.Errorf("Expected error but got nil")
		}
		if diff := cmp.Diff(uc.want, got); diff != "" {
			t.Errorf("unexpected diff (-want +got): %s", diff)
		}
	}
}
