// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"cloud.google.com/go/storage"
)

func TestDownloadHAndler(t *testing.T) {
	t.Parallel()
	gsa := &archiveServer{
		gsClient: fakeGSClient{
			objects: map[string]*fakeGSObject{
				"bucket/path/to/file": {
					exists: true,
					attrs: &storage.ObjectAttrs{
						Size:        99,
						ContentType: "text",
						MD5:         []byte("this is the content"),
						CRC32C:      uint32(1984),
					},
					content: "this is the content",
				},
			},
		},
	}
	r := httptest.NewRequest("GET", "http:/download/bucket/path/to/file", strings.NewReader(""))
	w := httptest.NewRecorder()
	gsa.downloadHandler(w, r)
	res := w.Result()
	if res.StatusCode != 200 {
		t.Errorf("ot%d,  %d ", 200, res.StatusCode)
	}
	if res.ContentLength != 99 {
		t.Errorf("Content length expect %d but got %d ", 99, res.ContentLength)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("err expect nil but got %s", err.Error())
	}
	if b := string(body); b != "this is the content" {
		t.Errorf("Body expect `this is the content` but got %s", b)
	}

	r = httptest.NewRequest("GET", "http:/download/wrong-bucket/path/to/file", strings.NewReader(""))
	w = httptest.NewRecorder()
	gsa.downloadHandler(w, r)
	res = w.Result()
	if res.StatusCode != 404 {
		t.Errorf("Status code expect %d but got %d ", 404, res.StatusCode)
	}

}

func TestWriteToHeader(t *testing.T) {
	t.Parallel()
	objAttrs := &storage.ObjectAttrs{
		ContentType: "fake-type",
		Size:        2048,
		MD5:         []byte("hi there"),
		CRC32C:      uint32(123),
	}
	w := httptest.NewRecorder()
	writeToHeaderAndStatusOK(objAttrs, w)
	wantResponseWriterHeaders := []struct {
		header string
		want   string
	}{
		{"Content-Type", "fake-type"},
		{"Content-Length", "2048"},
		{"Accept-Ranges", "bytes"},
		{"Content-Hash-MD5", base64.StdEncoding.EncodeToString([]byte("hi there"))},
		{"Content-Hash-CRC32C", convertCRC32CToString(123)},
	}
	for _, tc := range wantResponseWriterHeaders {
		if got := w.Header().Get(tc.header); got != tc.want {
			t.Errorf("writeToHeaderResponse %q=%q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestParseURL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		url        string
		wantBucket string
		wantObject string
	}{
		{
			url:        "/download/bucket/path/to/file",
			wantBucket: "bucket",
			wantObject: "path/to/file",
		},
		{
			url:        "/download/fake-bucket/path/to/fake-file.txt",
			wantBucket: "fake-bucket",
			wantObject: "path/to/fake-file.txt",
		},
	}
	for _, tc := range tests {
		gotBucket, gotObject, err := parseURL(tc.url)
		if err != nil {
			t.Fatalf("parseURL(%v) failed unexpectedly; err=%s", tc.url, err)
		}
		if tc.wantBucket != gotBucket || tc.wantObject != gotObject {
			t.Errorf("parseURL(%v) = (%q, %q), want (%q, %q)", tc.url, gotBucket, gotObject, tc.wantBucket, tc.wantObject)
		}
	}
}

func TestParseURLErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		url        string
		wantErrMsg string
	}{
		{
			url:        "/download/bucket",
			wantErrMsg: "the URL doesn't have all of RPC, bucket and object path",
		},
		{
			url:        "/download/",
			wantErrMsg: "the URL doesn't have all of RPC, bucket and object path",
		},
		{
			url:        "/download//path/to/file",
			wantErrMsg: "bucket cannot be empty",
		},
		{
			url:        "/download/bucket/",
			wantErrMsg: "object cannot be empty",
		},
	}
	for _, tc := range tests {
		_, _, err := parseURL(tc.url)
		if err == nil || tc.wantErrMsg != err.Error() {
			t.Errorf("parseURL(%v) error got: %v, want %v", tc.url, err, tc.wantErrMsg)
		}
	}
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
