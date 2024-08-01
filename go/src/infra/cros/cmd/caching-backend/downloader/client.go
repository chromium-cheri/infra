// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
	"google.golang.org/api/transport"
)

// downloadClient specifies the APIs between archive-server and storage client.
// downloadClient interface is used mainly for testing purpose,
// since storage pkg does not provide test pkg.
type downloadClient interface {
	// getObject returns object handle given the storage object name.
	getObject(name *storageObjectName) storageObject
	// close closes the client.
	close() error
}

// storageObject specifies the APIs between archive-server and storage object.
type storageObject interface {
	// https://pkg.go.dev/cloud.google.com/go/storage#ObjectHandle.Attrs
	// storage.ErrObjectNotExist will be returned if the object is not found.
	Attrs(context.Context) (*storage.ObjectAttrs, error)
	// https://pkg.go.dev/cloud.google.com/go/storage#ObjectHandle.NewReader
	NewReader(context.Context) (io.ReadCloser, error)
	// https://pkg.go.dev/cloud.google.com/go/storage#ObjectHandle.NewRangeReader
	NewRangeReader(context.Context, int64, int64) (io.ReadCloser, error)
}

type gsObject struct {
	object *storage.ObjectHandle
}

func (c *gsObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	return c.object.Attrs(ctx)
}

func (c *gsObject) NewReader(ctx context.Context) (io.ReadCloser, error) {
	r, err := c.object.NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("new GS reader: %s", err)
	}
	return r, nil
}

func (c *gsObject) NewRangeReader(ctx context.Context, offset, length int64) (io.ReadCloser, error) {
	return c.object.NewRangeReader(ctx, offset, length)
}

func newRealClient(ctx context.Context, androidServer string, opts ...option.ClientOption) (downloadClient, error) {
	gs, err := storage.NewClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("new client for GS: %s", err)
	}
	hc, _, err := transport.NewHTTPClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("new client for android: %s", err)
	}
	return &realDownloadClient{gsClient: gs, androidClient: &androidClient{hc: hc, server: androidServer}}, nil
}

type realDownloadClient struct {
	gsClient      *storage.Client
	androidClient *androidClient
}

// We use "android-build" as a magic string to indicate the object is from a
// general GS bucket or from android build API server.
func (c *realDownloadClient) getObject(name *storageObjectName) storageObject {
	if name.bucket == "android-build" {
		return &androidObject{client: c.androidClient, path: name.path}
	}
	return &gsObject{c.gsClient.Bucket(name.bucket).Object(name.path)}
}

func (c *realDownloadClient) close() error {
	// There's no need to close androidClient as it's just an plain http client.
	return c.gsClient.Close()
}

// storageObjectName contains fields used to identify storage object.
type storageObjectName struct {
	bucket string
	path   string
}

type androidClient struct {
	hc     *http.Client
	server string
}

// request requests to the Android build API server.
//
// "path" is like
// '{rpc}/{buildid}/{target}/attemps/{attemptid}/artifacts/{artifactsid}'.
//
// "alt" specifies what data to return, which can be either: 'json' the metadata
// in json format (the default); or 'media' the raw file content.
func (c *androidClient) request(ctx context.Context, path, alt string) (*http.Response, error) {
	url := fmt.Sprintf("%s/%s?alt=%s", c.server, path, alt)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("android client request: %s", err)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("android client request: %s", err)
	}
	if resp.StatusCode != http.StatusOK {
		info, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("android client request: %d: %s", resp.StatusCode, info)
	}
	return resp, nil
}

type androidObject struct {
	client *androidClient
	path   string
}

func (c *androidObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	resp, err := c.client.request(ctx, c.path, "json")
	if err != nil {
		return nil, fmt.Errorf("attrs: %s", err)
	}
	content, err := io.ReadAll(resp.Body)
	resp.Body.Close()

	// The response is some metadata in json format and we need to parse them and
	// convert to the result type.
	data := struct {
		Name        string `json:"name"`
		Size        int64  `json:"size,string"`
		ContentType string `json:"contentType"`
	}{}
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, fmt.Errorf("attrs: %s", err)
	}
	return &storage.ObjectAttrs{Name: data.Name, Size: data.Size, ContentType: data.ContentType}, nil
}

func (c *androidObject) NewReader(ctx context.Context) (io.ReadCloser, error) {
	// "media" indicates that the response is the raw content of the file.
	resp, err := c.client.request(ctx, c.path, "media")
	if err != nil {
		return nil, fmt.Errorf("new android reader: %s", err)
	}
	return resp.Body, nil
}

func (c *androidObject) NewRangeReader(context.Context, int64, int64) (io.ReadCloser, error) {
	// TODO(guocb): implement this later.
	return nil, nil
}
