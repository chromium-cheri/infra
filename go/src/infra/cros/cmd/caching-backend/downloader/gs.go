// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"io"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

type gsClient interface {
	GetObject(bucket string, object string) gsObject
	Close() error
}

type gsObject interface {
	Attrs(context.Context) (*storage.ObjectAttrs, error)
	NewReader(context.Context) (io.ReadCloser, error)
}

type realGSClient struct {
	gsClient *storage.Client
}

type realGSObject struct {
	gsObject *storage.ObjectHandle
}

func (c realGSObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	return c.gsObject.Attrs(ctx)
}

func (c realGSObject) NewReader(ctx context.Context) (io.ReadCloser, error) {
	r, err := c.gsObject.NewReader(ctx)
	return io.ReadCloser(r), err
}

func newRealClient(ctx context.Context, creds string) (gsClient, error) {
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(creds))
	return realGSClient{
		gsClient: client,
	}, err
}

func (c realGSClient) GetObject(bucket string, object string) gsObject {
	return realGSObject{c.gsClient.Bucket(bucket).Object(object)}
}

func (c realGSClient) Close() error {
	return c.gsClient.Close()
}
