// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"context"
	"fmt"

	u "go.chromium.org/infra/cros/satlab/satlabrpcserver/utils"
	"go.chromium.org/luci/common/logging"
)

type ZipJobLogTask struct {
	Id   string
	Path string
	Out  string
}

func ZipLog(ctx context.Context, task ZipJobLogTask) (string, error) {
	filename := fmt.Sprintf("logs-%s.tar.gz", task.Id)
	out := fmt.Sprintf("%s%s", task.Out, filename)
	logging.Infof(ctx, "zip logs output: %s", out)
	if err := u.TarGz(task.Path, out); err != nil {
		logging.Errorf(ctx, "got an error while zipping logs: %s", err.Error())
		return "", err
	}
	return out, nil
}
