// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io"
	"strings"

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

type fakeGSClient struct {
	objects map[string]*fakeGSObject
}
type fakeGSObject struct {
	attrs   *storage.ObjectAttrs
	content string
	exists  bool
}

func (c fakeGSObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	var err error
	if !c.exists {
		err = fmt.Errorf("storage: object doesn't exist")
	}
	return c.attrs, err
}
func (c fakeGSObject) NewReader(ctx context.Context) (io.ReadCloser, error) {
	var err error
	if !c.exists {
		err = fmt.Errorf("storage: object doesn't exist")
	}
	return io.NopCloser(strings.NewReader(c.content)), err
}

func (c fakeGSClient) GetObject(bucket string, object string) gsObject {
	key := bucket + "/" + object
	if _, ok := c.objects[key]; !ok {
		c.objects[key] = &fakeGSObject{}
	}
	return c.objects[key]
}

func (fakeGSClient) Close() error {
	return nil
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
