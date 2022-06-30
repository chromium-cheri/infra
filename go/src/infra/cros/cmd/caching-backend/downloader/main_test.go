// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package main

import (
	"encoding/base64"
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
		t.Errorf("Status code expect %d but got %d ", 200, res.StatusCode)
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
	gsa := &archiveServer{}
	objAttrs := &storage.ObjectAttrs{
		ContentType: "fake-type",
		Size:        2048,
		MD5:         []byte("hi there"),
		CRC32C:      uint32(123),
	}
	w := httptest.NewRecorder()
	gsa.writeToHeader(objAttrs, w)

	expectVal := "fake-type"
	gotVal := w.Header().Get("Content-Type")
	if expectVal != gotVal {
		t.Errorf("Content-Type expect %s but got %s", expectVal, gotVal)
	}
	expectVal = "2048"
	gotVal = w.Header().Get("Content-Length")
	if expectVal != gotVal {
		t.Errorf("Content-Length expect %s but got %s", expectVal, gotVal)
	}
	expectVal = "bytes"
	gotVal = w.Header().Get("Accept-Ranges")
	if expectVal != gotVal {
		t.Errorf("Accept-Ranges expect %s but got %s", expectVal, gotVal)
	}
	expectVal = base64.StdEncoding.EncodeToString([]byte("hi there"))
	gotVal = w.Header().Get("Content-Hash-MD5")
	if expectVal != gotVal {
		t.Errorf("Content-Hash-MD5 %s but got %s", expectVal, gotVal)
	}
	expectVal = gsa.convertCRC32CToString(123)
	gotVal = w.Header().Get("Content-Hash-CRC32C")
	if expectVal != gotVal {
		t.Errorf("Content-Hash-CRC32C expect %s but got %s", expectVal, gotVal)
	}
}

func TestParseURL(t *testing.T) {
	t.Parallel()
	gsa := &archiveServer{}
	action, bucket, object, err := gsa.parseURL("/download/bucket/path/to/file")
	if err != nil {
		t.Errorf("expect 'nil' but got err: '%s'", err)
	}
	if action != "download" {
		t.Errorf("action expect 'download' but got '%s'", action)
	}
	if bucket != "bucket" {
		t.Errorf("bucket expect 'bucket' but got '%s'", bucket)
	}
	if object != "path/to/file" {
		t.Errorf("object expect 'path/to/file' but got '%s'", object)
	}

	_, _, _, err = gsa.parseURL("/download/bucket")
	if err == nil || err.Error() != "invalid url" {
		t.Errorf("expect 'invalid_url' error but got '%s'", err)
	}

	_, _, _, err = gsa.parseURL("/download/")
	if err == nil || err.Error() != "invalid url" {
		t.Errorf("expect 'invalid_url' error but got '%s'", err)
	}

	_, _, _, err = gsa.parseURL("/upload/bucket/path/to/file")
	if err == nil || err.Error() != "invalid action: upload" {
		t.Errorf("expect 'invalid action: upload' error but got '%s'", err)
	}

	_, _, _, err = gsa.parseURL("/download//path/to/file")
	if err == nil || err.Error() != "bucket cannot be empty" {
		t.Errorf("expect 'bucket cannot be empty' error but got '%s'", err)
	}
	_, _, _, err = gsa.parseURL("/download/bucket/")
	if err == nil || err.Error() != "object cannot be empty" {
		t.Errorf("expect 'object cannot be empty' error but got '%s'", err)
	}
}
