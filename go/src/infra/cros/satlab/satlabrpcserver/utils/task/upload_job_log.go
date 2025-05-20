// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"context"
	"fmt"
	"io"
	"os"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"

	"go.chromium.org/infra/cros/satlab/common/site"
)

type UploadJobLogTask struct {
	Id   string
	File string
}

func UploadLog(ctx context.Context, task UploadJobLogTask) (string, error) {
	opts := option.WithCredentialsFile(site.GetServiceAccountPath())
	c, err := storage.NewClient(ctx, opts)
	if err != nil {
		return "", err
	}
	defer c.Close()

	f, err := os.Open(task.File)
	if err != nil {
		return "", err
	}
	defer f.Close()

	o := fmt.Sprintf("job_logs/logs-%s", task.Id)
	wc := c.Bucket(site.GetGCSImageBucket()).Object(o).NewWriter(ctx)
	if _, err := io.Copy(wc, f); err != nil {
		return "", err
	}
	if err := wc.Close(); err != nil {
		return "", err
	}

	return fmt.Sprintf(
		site.GCSBucketLinkTemplate, site.GetGCSImageBucket(), o,
	), nil
}
