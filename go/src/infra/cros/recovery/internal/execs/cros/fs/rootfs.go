// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fs

import (
	"context"
	"strings"
	"time"

	"infra/cros/recovery/internal/execs"
)

type RootFSInfo struct {
	// If true, rootfs is accessed using fs-verity
	Verity bool
}

func ReadRootFSInfo(ctx context.Context, r execs.Runner) (*RootFSInfo, error) {
	// Check if rootdev outputs /dev/dm
	output, err := r(ctx, time.Minute, "rootdev")
	if err != nil {
		return nil, err
	}
	verity := false
	if strings.Contains(output, "/dev/dm") {
		verity = true
	}
	return &RootFSInfo{
		Verity: verity,
	}, nil
}
