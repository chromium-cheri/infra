// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package linux

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
)

var PathHasEnoughValueTests = []struct {
	testName       string
	runner         components.Runner
	typeOfSpace    SpaceType
	minSpaceNeeded float64
	expectedErr    error
}{
	{
		"Path Exist, Enough Disk Storage, no error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", nil
			}
			if strings.HasPrefix(cmd, "df -P") {
				return `
					/xxx/yyy/root         828753   164335      622245      21% /
				`, nil
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		SpaceTypeDisk,
		0.6,
		nil,
	},
	{
		"Path Exist, Enough Inode Storage, no error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", nil
			}
			if strings.HasPrefix(cmd, "df -Pi") {
				return `
					/xxx/yyy/root         828753   164335      622245      21% /
				`, nil
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		SpaceTypeInode,
		100,
		nil,
	},
	{
		"Path Not Exist, Enough Disk Storage, path exist error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", errors.Reason("runner: path not exist").Err()
			}
			if strings.HasPrefix(cmd, "df -P") {
				return `
					/xxx/yyy/root         828753   164335      622245      21% /
				`, nil
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		SpaceTypeDisk,
		0.6,
		errors.Reason("path exist").Err(),
	},
	{
		"Path Exist, Not Enough Disk Storage, no enough disk space error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", nil
			}
			if strings.HasPrefix(cmd, "df -P") {
				return `
					/xxx/yyy/root         828753   164335      622245      21% /
				`, nil
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		SpaceTypeDisk,
		9999,
		errors.Reason("Not enough free disk").Err(),
	},
}

func TestPathHasEnoughValue(t *testing.T) {
	t.Parallel()
	for _, tt := range PathHasEnoughValueTests {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			actualErr := PathHasEnoughValue(ctx, tt.runner, "test_dut", "test_path", tt.typeOfSpace, tt.minSpaceNeeded)
			if actualErr != nil && tt.expectedErr != nil {
				if !strings.Contains(actualErr.Error(), tt.expectedErr.Error()) {
					t.Errorf("Expected error %q, but got %q", tt.expectedErr, actualErr)
				}
			}
			if (actualErr == nil && tt.expectedErr != nil) || (actualErr != nil && tt.expectedErr == nil) {
				t.Errorf("Expected error %q, but got %q", tt.expectedErr, actualErr)
			}
		})
	}
}

var PathOccupiedSpacePercentageTests = []struct {
	testName           string
	runner             components.Runner
	expectedPercentage float64
	expectedErr        error
}{
	{
		"Path Exist, 21 percent occupied space, no error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", nil
			}
			if strings.HasPrefix(cmd, "df") {
				return `
					/xxx/yyy/root         828753   164335      622245      21% /
				`, nil
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		21,
		nil,
	},
	{
		"Path Exist, runner error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", nil
			}
			if strings.HasPrefix(cmd, "df") {
				return "", errors.Reason("runner: df command not found").Err()
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		-1,
		errors.Reason("path occupied space percentage: runner: df command not found").Err(),
	},
	{
		"Path Exist, convert float error",
		func(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
			if strings.HasPrefix(cmd, "test -e") {
				return "", nil
			}
			if strings.HasPrefix(cmd, "df") {
				return `
					/xxx/yyy/root         828753   164335      622245      test% /
				`, nil
			}
			return "", errors.Reason("runner: cmd not recognized").Err()
		},
		-1,
		errors.Reason("path occupied space percentage: strconv.ParseFloat").Err(),
	},
}

func TestPathOccupiedSpacePercentage(t *testing.T) {
	t.Parallel()
	for _, tt := range PathOccupiedSpacePercentageTests {
		tt := tt
		t.Run(tt.testName, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			actualPercentage, actualErr := PathOccupiedSpacePercentage(ctx, tt.runner, "test_path")
			if actualErr != nil && tt.expectedErr != nil {
				if !strings.Contains(actualErr.Error(), tt.expectedErr.Error()) {
					t.Errorf("Expected error %q, but got %q", tt.expectedErr, actualErr)
				}
			}
			if (actualErr == nil && tt.expectedErr != nil) || (actualErr != nil && tt.expectedErr == nil) {
				t.Errorf("Expected error %q, but got %q", tt.expectedErr, actualErr)
			}
			if actualPercentage != tt.expectedPercentage {
				t.Errorf("Expected percentage: %v, but got: %v", tt.expectedPercentage, actualPercentage)
			}
		})
	}
}
