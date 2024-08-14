// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dolos

import (
	"context"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	dolosSubCmdFindUart = "find-uartname"
)

func DolosFindUart(ctx context.Context, info *execs.ExecInfo) (string, error) {

	output, err := RunDolosCommand(ctx, info, dolosSubCmdFindUart)

	if err != nil {
		return "", errors.Annotate(err, "unable to get dolos UART").Err()
	}

	var decoded FindUartNameResponse
	if err := protojson.Unmarshal([]byte(output), &decoded); err != nil {
		return "", errors.Annotate(err, "update dolos UART: fail to parse results").Err()
	}
	log.Infof(ctx, "Found dolos uartname %s.", decoded.GetUartname())
	return decoded.GetUartname(), nil
}
