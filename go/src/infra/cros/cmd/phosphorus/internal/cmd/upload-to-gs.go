// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/phosphorus"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/gcloud/gs"

	gsmulti "infra/cros/cmd/phosphorus/internal/gs_multi"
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

func (c *uploadToGSRun) newGSClient(ctx context.Context) (gs.Client, error) {
	return newAuthenticatedGSClient(ctx, &c.authFlags)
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

	cli, err := c.newGSClient(ctx)
	if err != nil {
		return err
	}

	if err != nil {
		return err
	}

	return runGSUploadStep(ctx, cli, r)
}

func validateUploadToGSRequest(r phosphorus.UploadToGSRequest) error {
	missingArgs := make([]string, 0)
	if r.GetConfig().GetTask().GetSynchronousOffloadDir() == "" {
		missingArgs = append(missingArgs, "offload dir")
	}

	if r.GetBucket() == "" {
		missingArgs = append(missingArgs, "GS bucket")
	} else if !isValidPath(r.GetBucket()) {
		missingArgs = append(missingArgs, "valid GS bucket")
	}

	if len(missingArgs) > 0 {
		return errors.Reason("no %s provided", strings.Join(missingArgs, ", ")).Err()
	}

	return nil
}

// runGSUploadStep uploads all files in the specified directory to GS.
// It is a wrapper around gsutil.
func runGSUploadStep(ctx context.Context, client gs.Client, r phosphorus.UploadToGSRequest) error {
	gsPath := genFullGsURL(r)
	localPath := r.GetConfig().GetTask().GetSynchronousOffloadDir()
	w, err := gsmulti.NewDirWriter(localPath, gsPath, client)
	if err != nil {
		return err
	}
	if _, err = w.DirWrite(); err != nil {
		return err
	}
	// TODO(1022986): Report GS path in output JSON
	return nil
}

func isValidPath(path string) bool {
	coercedPath := gs.Path(path)
	b, f := coercedPath.Split()
	coercedPath = gs.MakePath(b, f)
	return string(coercedPath) == path
}

func newAuthenticatedTransport(ctx context.Context, f *authcli.Flags) (http.RoundTripper, error) {
	o, err := f.Options()
	if err != nil {
		return nil, errors.Annotate(err, "create authenticated transport").Err()
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	return a.Transport()
}

func newAuthenticatedGSClient(ctx context.Context, f *authcli.Flags) (gs.Client, error) {
	t, err := newAuthenticatedTransport(ctx, f)
	if err != nil {
		return nil, err
	}
	return gs.NewProdClient(ctx, t)
}

func genFullGsURL(r phosphorus.UploadToGSRequest) gs.Path {
	bucket := r.GetBucket()
	return gs.MakePath(bucket, "").Concat("synchronous_offloads", r.GetTaskId())
}
