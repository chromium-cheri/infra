// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"io"

	"cloud.google.com/go/storage"
)

type gsClient interface {
	GetObject(bucket, object string) gsObject
}

type gsObject interface {
	Attrs(context.Context) (*storage.ObjectAttrs, error)
	NewReader(context.Context) (io.Reader, error)
}


type fakeGSClient struct {}

func (fakeGSClient) (bucket, object string) gsObject {}

type realGSClient struct {
	gsClient *storage.Client
}

func newRealClient(ctx context.Context, creds string) gsClient {
	return realGSClient{
		storage.NewClient(ctx, option.WithCredentialsFile(crds))
	}
}

func (c realGSClient) (bucket, object string) gsObject {
	return c.gsClient.Bucket(bucket).Object(objectg)
}
