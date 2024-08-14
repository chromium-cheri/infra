// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dolos

import (
	"context"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
)

const (
	dolosSubCmdVersion = "version"
)

func DolosGetVersion(ctx context.Context, info *execs.ExecInfo) (string, error) {

	output, err := RunDolosCommand(ctx, info, dolosSubCmdVersion)
	if err != nil {
		return "", errors.Annotate(err, "unable to retrieve dolos version").Err()
	}

	var decoded GetVersionResponse
	err = protojson.Unmarshal([]byte(output), &decoded)
	if err != nil {
		return "", errors.Annotate(err, "determine dolos version").Err()
	}

	return decoded.GetVersion(), nil
}
