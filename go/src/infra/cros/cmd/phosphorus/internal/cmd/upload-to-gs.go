// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/phosphorus"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
)

// UploadToGS subcommand: Upload selected directory to Google Storage.
func UploadToGS(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "upload-to-gs -input_json /path/to/input.json",
		ShortDesc: "Upload files to Google Storage.",
		LongDesc:  `Upload files to Google Storage. A wrapper around 'gsutil'.`,
		CommandRun: func() subcommands.CommandRun {
			c := &uploadToGSRun{}
			c.Flags.StringVar(&c.inputPath, "input_json", "", "Path that contains JSON encoded test_platform.phosphorus.UploadToGSRequest")
			c.Flags.StringVar(&c.outputPath, "output_json", "", "Path that will contain JSON encoded test_platform.phosphorus.UploadToGSResponse")
			c.authFlags.Register(&c.Flags, authOpts)
			return c
		},
	}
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
	missingArgs := make([]string, 0)
	if r.GetConfig().GetTask().GetSynchronousOffloadDir() == "" {
		missingArgs = append(missingArgs, "offload dir")
	}

	if r.GetBucket() == "" {
		missingArgs = append(missingArgs, "GS bucket")
	}

	if len(missingArgs) > 0 {
		return errors.Reason("no %s provided", strings.Join(missingArgs, ", ")).Err()
	}

	return nil
}

// runGSUploadStep uploads all files in the specified directory to GS.
// It is a wrapper around gsutil.
func runGSUploadStep(ctx context.Context, r phosphorus.UploadToGSRequest) error {
	fullBucket := genFullGsURL(r)
	path := filepath.Clean(filepath.FromSlash(r.GetConfig().GetTask().GetSynchronousOffloadDir()))
	// TODO(jkop) Expand //go/src/infra/tools/gsutil to include more functionality
	// and replace this call with use of that lib
	cmd := exec.Command("gsutil", "-m", "cp", "-r", fmt.Sprintf("%s/", path), fullBucket)
	if err := cmd.Run(); err != nil {
		return err
	}
	// TODO(1022986): Report GS path in output JSON
	return nil
}

func genFullGsURL(r phosphorus.UploadToGSRequest) string {
	bucket := r.GetBucket()
	if !strings.HasPrefix(bucket, "gs://") {
		bucket = strings.Join([]string{"gs://", bucket}, "")
	}
	return strings.Join([]string{"sync_offloads", bucket, r.GetTaskId()}, "/")
}
