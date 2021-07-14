// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package loader provides functionality to load configuration and verify it.
package loader

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/proto"
)

// Load performs loading the configuration source with data validation.
// TODO(otabek@): Add data validation for loaded config.
func Load(ctx context.Context, r io.Reader) (*proto.Configuration, error) {
	if r == nil {
		return nil, errors.Reason("load configuration: reader is not provided").Err()
	}
	var data []byte
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}
	fmt.Println("hello")
	log.Debug(ctx, "Load configuration: using provided custom config.")
	config := proto.Configuration{}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}
	// TODO(otabek@): Verify only critical action can have recovery actions.
	// TODO(otabek@): Verify if all used exec is exist in recovery.
	return &config, nil
}
