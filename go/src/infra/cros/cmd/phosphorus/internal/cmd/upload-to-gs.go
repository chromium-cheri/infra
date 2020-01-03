// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/phosphorus"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
)

// UploadToGS subcommand: Upload selected directory to Google Storage.
var UploadToGS = &subcommands.Command{
	UsageLine: "upload-to-gs -input_json /path/to/input.json",
	ShortDesc: "Upload files to Google Storage or fail the recipe.",
	LongDesc: `Upload files to Google Storage or fail the recipe.

A wrapper around 'gsutil'.`,
	CommandRun: func() subcommands.CommandRun {
		c := &uploadToGSRun{}
		c.Flags.StringVar(&c.inputPath, "local_path", "", "Path that contains JSON encoded test_platform.phosphorus.UploadToGSRequest")
		return c
	},
}

type uploadToGSRun struct {
	commonRun
}

func (c *uploadToGSRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *uploadToGSRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var r phosphorus.UploadToGSRequest
	if err := readJSONPb(c.inputPath, &r); err != nil {
		return err
	}

	if err := validateUploadToGSRequest(r); err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)

	return runGSUploadStep(ctx, r)
}

func validateUploadToGSRequest(r phosphorus.UploadToGSRequest) error {
	missingArgs := getCommonMissingArgs(r.Config)

	if len(missingArgs) > 0 {
		return errors.Reason("no %s provided", strings.Join(missingArgs, ", ")).Err()

	}

	if r.GetBucket() == "" {
		return errors.Reason("no GS bucket provided").Err()
	}

	return nil
}

// runGSUploadStep uploads all files in the specified directory to GS.
// It is a wrapper around gsutil.
func runGSUploadStep(ctx context.Context, r phosphorus.UploadToGSRequest) error {
	// TODO(jkop): Run in parallel
	fullBucket := genFullGsURL(r)
	for _, path := range r.GetLocalPaths() {
		// TODO(jkop) Expand //go/src/infra/tools/gsutil to include more functionality
		// and replace this call with use of that lib
		cmd := exec.Command("gsutil", "-m", "cp", "-r", fmt.Sprintf("%s/**", path), fullBucket)
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

func genFullGsURL(r phosphorus.UploadToGSRequest) string {
	bucket := r.GetBucket()
	if !strings.HasPrefix(bucket, "gs://") {
		bucket = strings.Join([]string{"gs://", bucket}, "")
	}
	return strings.Join([]string{"sync_offloads", bucket, r.GetTaskId()}, "/")
}
