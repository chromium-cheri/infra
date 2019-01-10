// Copyright 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logstore

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"path"

	"cloud.google.com/go/storage"
	"google.golang.org/appengine/file"
)

// Upload uploads data to logstore and returns logPath.
// data will be compressed.
func Upload(ctx context.Context, prefix string, data []byte) (string, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to create storage client: %v", err)
	}
	defer client.Close()

	bkt, err := file.DefaultBucketName(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get DefaultBucketName: %v", err)
	}

	hd := sha256.Sum256(data)
	h := base64.URLEncoding.EncodeToString(hd[:])
	logPath := path.Join("upload", fmt.Sprintf("%s.%s.gz", prefix, h))

	w := client.Bucket(bkt).Object(logPath).NewWriter(ctx)
	// This is for early return.
	defer w.Close()

	w.ContentEncoding = "gzip"

	gw := gzip.NewWriter(w)
	// This is for early return.
	defer gw.Close()

	_, err = gw.Write(data)
	if err != nil {
		return "", fmt.Errorf("failed to write data: %v", err)
	}

	err = gw.Close()
	if err != nil {
		return "", fmt.Errorf("failed to close gzip writer: %v", err)
	}

	err = w.Close()
	if err != nil {
		return "", fmt.Errorf("failed to close storage object writer: %v", err)
	}

	return logPath, nil
}
