// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package storage

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

type runnerResponse struct {
	out string
	err error
}

var DetectInternalStorageTests = []struct {
	name  string
	out   string
	calls map[string]runnerResponse
}{
	{
		"nothing",
		"",
		map[string]runnerResponse{
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_mmc_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_nvme_nss"):  {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ufs_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ata_disks"): {},
		},
	},
	{
		"mmc",
		"/dev/mmc1",
		map[string]runnerResponse{
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_mmc_disks"): {out: "mmc1"},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_nvme_nss"):  {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ufs_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ata_disks"): {},
		},
	},
	{
		"nvme",
		"/dev/disk4",
		map[string]runnerResponse{
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_mmc_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_nvme_nss"):  {out: "disk4"},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ufs_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ata_disks"): {},
		},
	},
	{
		"ufs",
		"/dev/disk2",
		map[string]runnerResponse{
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_mmc_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_nvme_nss"):  {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ufs_disks"): {out: "disk2"},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ata_disks"): {},
		},
	},
	{
		"ata",
		"/dev/disk1",
		map[string]runnerResponse{
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_mmc_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_nvme_nss"):  {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ufs_disks"): {},
			fmt.Sprintf(storageDetectionPrefix, "list_fixed_ata_disks"): {out: "disk1"},
		},
	},
}

func TestDetectInternalStorage(t *testing.T) {
	t.Parallel()
	for _, tt := range DetectInternalStorageTests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()

			run := func(_ context.Context, _ time.Duration, c string, args ...string) (string, error) {
				cmd := c + strings.Join(args, " ")
				if v, ok := tt.calls[cmd]; ok {
					return v.out, v.err
				}
				return "", fmt.Errorf("Not implemented")
			}
			got := DetectInternalStorage(ctx, run)
			if diff := cmp.Diff(got, tt.out); diff != "" {
				t.Errorf("TestDetectInternalStorage %q: diff: %v got:%q; expected:%q", tt.name, diff, got, tt.out)
			}
		})
	}
}
