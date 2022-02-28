// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package upload

import (
	"context"

	"go.chromium.org/luci/common/errors"
	lucigs "go.chromium.org/luci/common/gcloud/gs"

	"infra/libs/skylab/gs"
)

// Params is a collection of parameters for uploading a directory.
type Params struct {
	// Dir is the path to the primary directory to offload.
	//
	// Example: /path/to/swarming/logs
	Dir string
	// GSURL is the destination path.
	GSURL string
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
	return merr.AsError()
}
