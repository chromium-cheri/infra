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
	dolosSubCmdGetStatus = "get-status"
)

func DolosGetStatus(ctx context.Context, info *execs.ExecInfo) (string, error) {

	output, err := RunDolosCommand(ctx, info, dolosSubCmdGetStatus)
	if err != nil {
		return "", errors.Annotate(err, "unable to get dolos status").Err()
	}
	var decoded GetStatusResponse
	err = protojson.Unmarshal([]byte(output), &decoded)
	if err != nil {
		return "", errors.Annotate(err, "determine dolos state").Err()
	}

	return decoded.GetStatus().String(), nil
}
