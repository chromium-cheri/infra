// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package vpd provide ability to read and update VPD values.
package vpd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
)

const (
	// setVPDValuesCmdGlob set the value of VPD key from RO_VPD partition by name.
	setVPDValuesCmdGlob = "vpd -s %s=%s"
)

// Read read vpd value of VPD.
func Read(ctx context.Context, run components.Runner, timeout time.Duration, key string) (string, error) {
	return read(ctx, run, "", timeout, key)
}

// ReadRO read vpd value of VPD from RO_VPD partition.
func ReadRO(ctx context.Context, run components.Runner, timeout time.Duration, key string) (string, error) {
	return read(ctx, run, "RO_VPD", timeout, key)
}

func read(ctx context.Context, run components.Runner, partion string, timeout time.Duration, key string) (string, error) {
	errorMessage := "read vpd"
	cmd := "vpd"
	if partion != "" {
		cmd = fmt.Sprintf("%s -i %s", cmd, partion)
		errorMessage = fmt.Sprintf("%s of %q partition", errorMessage, partion)
	}
	errorMessage = fmt.Sprintf("%s for %q", errorMessage, key)
	cmd = fmt.Sprintf("%s -g %s", cmd, key)
	out, err := run(ctx, timeout, cmd)
	if err != nil {
		return "", errors.Annotate(err, errorMessage).Err()
	}
	return strings.TrimSpace(out), nil
}

// Set sets vpd value of VPD by key.
func Set(ctx context.Context, run components.Runner, timeout time.Duration, value, key string) error {
	cmd := fmt.Sprintf("vpd -s %s=%s", key, value)
	_, err := run(ctx, timeout, cmd)
	return errors.Annotate(err, "set vpd for %q:%q", key, value).Err()
}
