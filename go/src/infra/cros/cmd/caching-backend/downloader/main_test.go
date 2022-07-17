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
						MD5:         []byte("randomHashString"),
						CRC32C:      uint32(1984),
					},
					content: "this is the content",
				},
			},
		},
	}
	tests := []struct {
		method            string
		url               string
		wantStatusCode    int
		wantContentLength int
		wantBody          string
		wantContentType   string
		wantMD5           string
		wantCRC32C        string
	}{
		{
			method:            "GET",
			url:               "/download/bucket/path/to/file",
			wantStatusCode:    200,
			wantContentLength: 99,
			wantBody:          "this is the content",
			wantContentType:   "text",
			wantMD5:           base64.StdEncoding.EncodeToString([]byte("randomHashString")),
			wantCRC32C:        "AAAHwA==",
		},
		{
			method:            "GET",
			url:               "/download/wrong-bucket/path/to/file",
			wantStatusCode:    404,
			wantBody:          "GET:/download/wrong-bucket/path/to/file process request error: GET:/download/wrong-bucket/path/to/file gsObject.Attrs error: storage: object doesn't exist\n",
			wantContentLength: -1,
			wantContentType:   "text/plain; charset=utf-8",
		},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.method+" "+tc.url, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(tc.method, tc.url, strings.NewReader(""))
			w := httptest.NewRecorder()
			gsa.downloadHandler(w, r)
			res := w.Result()
			if res.StatusCode != tc.wantStatusCode {
				t.Errorf("StatusCode = %d, want %d", res.StatusCode, tc.wantStatusCode)
			}
			if res.ContentLength != int64(tc.wantContentLength) {
				t.Errorf("ContentLength = %d, want %d", res.ContentLength, tc.wantContentLength)
			}
			if gotContentType := res.Header.Get("Content-Type"); gotContentType != tc.wantContentType {
				t.Errorf("Content-Type = %q, want %q", gotContentType, tc.wantContentType)
			}
			if gotMD5 := res.Header.Get("Content-Hash-MD5"); gotMD5 != tc.wantMD5 {
				t.Errorf("Content-Hash-MD5 = %q, want %q", gotMD5, tc.wantMD5)
			}
			if gotCRC32C := res.Header.Get("Content-Hash-CRC32C"); gotCRC32C != tc.wantCRC32C {
				t.Errorf("Content-Hash-CRC32C = %q, want %q", gotCRC32C, tc.wantCRC32C)
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Errorf("err = %s, want nil", err.Error())
			}
			if b := string(body); b != tc.wantBody {
				t.Errorf("Body = %q, want %q", b, tc.wantBody)
			}
		})
	}
}

func TestWriteHeaderAndStatusOK(t *testing.T) {
	t.Parallel()
	objAttrs := &storage.ObjectAttrs{
		ContentType: "fake-type",
		Size:        2048,
		MD5:         []byte("hi there"),
		CRC32C:      uint32(123),
	}
	w := httptest.NewRecorder()
	writeHeaderAndStatusOK(objAttrs, w)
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
		t.Run(tc.header, func(t *testing.T) {
			if got := w.Header().Get(tc.header); got != tc.want {
				t.Errorf("writeHeaderResponse %q=%q, want %q", tc.header, got, tc.want)
			}
		})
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
		tc := tc
		t.Run(tc.url, func(t *testing.T) {
			t.Parallel()
			got, err := parseURL(tc.url)
			if err != nil {
				t.Fatalf("parseURL(%v) failed unexpectedly; err=%s", tc.url, err)
			}
			if tc.wantBucket != got.bucket || tc.wantObject != got.path {
				t.Errorf("parseURL(%v) = (%q, %q), want (%q, %q)", tc.url, got.bucket, got.path, tc.wantBucket, tc.wantObject)
			}
		})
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
		tc := tc
		t.Run(tc.url, func(t *testing.T) {
			t.Parallel()
			_, err := parseURL(tc.url)
			if err == nil || tc.wantErrMsg != err.Error() {
				t.Errorf("parseURL(%v) error got: %v, want %v", tc.url, err, tc.wantErrMsg)
			}
		})
	}
}

type fakeGSObject struct {
	attrs   *storage.ObjectAttrs
	content string
	exists  bool
}

func (c fakeGSObject) Attrs(ctx context.Context) (*storage.ObjectAttrs, error) {
	var err error
	if !c.exists {
		err = storage.ErrObjectNotExist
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

type fakeGSClient struct {
	objects map[string]*fakeGSObject
}

func (c fakeGSClient) getObject(name gsObjectName) gsObject {
	key := name.bucket + "/" + name.path
	if _, ok := c.objects[key]; !ok {
		c.objects[key] = &fakeGSObject{}
	}
	return c.objects[key]
}

func (fakeGSClient) Close() error {
	return nil
}
