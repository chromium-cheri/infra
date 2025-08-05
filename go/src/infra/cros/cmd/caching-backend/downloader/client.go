// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"cloud.google.com/go/storage"
	"google.golang.org/api/googleapi"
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
		return nil, fmt.Errorf("new GS reader: %w", err)
	}
	return r, nil
}

func (c *gsObject) NewRangeReader(ctx context.Context, offset, length int64) (io.ReadCloser, error) {
	return c.object.NewRangeReader(ctx, offset, length)
}

func newRealClient(ctx context.Context, androidServer string, opts ...option.ClientOption) (downloadClient, error) {
	gs, err := storage.NewClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("new client for GS: %w", err)
	}
	hc, _, err := transport.NewHTTPClient(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("new client for android: %w", err)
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
	// There's no need to close androidClient as it's a basic http client.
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
func (c *androidClient) request(ctx context.Context, path string) (*http.Response, error) {
	url := fmt.Sprintf("%s/%s", c.server, path)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("android client request: %w", err)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("android client request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		// The response from Android build API server is a JSON encoded
		// googleapi.Error.
		content, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		e := struct {
			Error googleapi.Error `json:"error"`
		}{}
		err = json.Unmarshal(content, &e)
		if err != nil {
			return nil, &googleapi.Error{Code: resp.StatusCode, Message: string(content)}
		}
		return nil, &e.Error
	}

	return resp, nil
}

type androidObject struct {
	client *androidClient
	path   string
}

func (c *androidObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	resp, err := c.client.request(ctx, c.metadataPath())
	if err != nil {
		return nil, fmt.Errorf("attrs: %w", err)
	}
	content, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	// The response is json encoded metadata, and we need to parse them and
	// convert to the target type.
	data := struct {
		Metadata struct {
			Name        string `json:"name"`
			Size        int64  `json:"size,string"`
			ContentType string `json:"contentType"`
			MD5         string `json:"md5"`
			CRC32C      uint32 `json:"crc32c"`
		} `json:"buildArtifactMetadata"`
	}{}
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, fmt.Errorf("attrs: json %q: %w", content, err)
	}
	md5Bytes, err := hex.DecodeString(data.Metadata.MD5)
	if err != nil {
		return nil, fmt.Errorf("attrs: failed to decode md5 hex string %q: %w", data.Metadata.MD5, err)
	}
	return &storage.ObjectAttrs{
		Name:        data.Metadata.Name,
		Size:        data.Metadata.Size,
		ContentType: data.Metadata.ContentType,
		MD5:         md5Bytes,
		CRC32C:      data.Metadata.CRC32C,
	}, nil
}

func (c *androidObject) NewReader(ctx context.Context) (io.ReadCloser, error) {
	// Downloading a build artifact using the v4 API is a 2-step process:
	// 1. Call BuildArtifactService.GetDownloadUrl method to get a signed URL.
	// 2. Download the build artifact to the desired location using the signed
	//    URL with an HTTP client.
	// First, get the signed URL.
	resp, err := c.client.request(ctx, c.rawContentPath())
	if err != nil {
		return nil, fmt.Errorf("new android reader (getting signed url): %w", err)
	}
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("new android reader (reading signed url response): %w", err)
	}
	_ = resp.Body.Close()

	data := struct {
		SignedURL string `json:"signedUrl"`
	}{}
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, fmt.Errorf("new android reader (parsing signed url json %q): %w", content, err)
	}

	if data.SignedURL == "" {
		return nil, fmt.Errorf("new android reader: signedUrl is empty in response")
	}

	// The download URL is a simple https GET, so we don't need to use the
	// authed client.
	downloadResp, err := http.Get(data.SignedURL)
	if err != nil {
		return nil, fmt.Errorf("new android reader (downloading from signed url): %w", err)
	}
	if downloadResp.StatusCode != http.StatusOK {
		_ = downloadResp.Body.Close()
		return nil, fmt.Errorf("new android reader (downloading from signed url): unexpected status %s", downloadResp.Status)
	}
	return downloadResp.Body, nil
}

func (c *androidObject) NewRangeReader(context.Context, int64, int64) (io.ReadCloser, error) {
	return nil, fmt.Errorf("android build API server doesn't support range requests")
}

func (c *androidObject) metadataPath() string {
	// See: https://developers.google.com/internal/android-build-infra/docs/reference/rest/v4/builds.attempts.artifacts/get
	return c.escapeArtifactPath()
}

func (c *androidObject) rawContentPath() string {
	// See: https://developers.google.com/internal/android-build-infra/docs/reference/rest/v4/builds.attempts.artifacts/getUrl
	return c.escapeArtifactPath() + "/url?redirect=true"
}

// escapeArtifactPath escapes the "/" in the artifact name.
//
// For an artifact name including "/", we need to replace it with "%2F" before
// we request the Android build API server.
func (c *androidObject) escapeArtifactPath() string {
	// The path is in format of
	// {rpc}/{bid}/{target}/attempts/{attemptsid}/artifacts/{artifactid}
	// The {artifactid} part (7th) needs to be escaped.
	parts := strings.SplitN(c.path, "/", 7)
	if len(parts) < 7 {
		// The path is in wrong format. Do nothing here and pass it to the caller
		// to handle it.
		return c.path
	}
	parts[6] = url.QueryEscape(parts[6])
	return strings.Join(parts, "/")
}
