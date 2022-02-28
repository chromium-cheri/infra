// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package upload

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"
	lucigs "go.chromium.org/luci/common/gcloud/gs"

	"infra/libs/skylab/gs"
)

type Params struct {
	// Dir is the path to the primary directory to offload.
	//
	// Example: /path/to/swarming/logs
	Dir string
	// ExtraDirs are additional directories to offload. The key of each entry in ExtraDirs is appended to GSURL.
	//
	// Example: ("servo", "/path/to/servo-logs") --> gs://path/to/all/logs/servo
	ExtraDirs map[string]string
	// GSURL is the destination path.
	GSURL string
	// UseF20 controls whether to use F20 or not.
	UseF20 bool
}

// MaxConcurrentUploads is a configurable max concurrent upload.
const maxConcurrentUploads = 10

// GSClient is a Google Storage client.
//
// This interface is a subset of the gs.Client interface.
type gsClient interface {
	NewWriter(p lucigs.Path) (lucigs.Writer, error)
}

// Upload a list of directories to Google Storage.
func Upload(ctx context.Context, gsClient gsClient, params *Params) error {
	var merr errors.MultiError
	dirWriter := gs.NewDirWriter(gsClient, maxConcurrentUploads)
	if err := dirWriter.WriteDir(ctx, params.Dir, lucigs.Path(params.GSURL)); err != nil {
		merr.MaybeAdd(errors.Annotate(err, "upload: upload main directory").Err())
	}
	for k, v := range params.ExtraDirs {
		path := fmt.Sprintf("%s/%s", params.GSURL, k)
		if err := dirWriter.WriteDir(ctx, v, lucigs.Path(path)); err != nil {
			merr.MaybeAdd(errors.Annotate(err, "upload: upload main directory").Err())
		}
	}
	return merr.AsError()
}
