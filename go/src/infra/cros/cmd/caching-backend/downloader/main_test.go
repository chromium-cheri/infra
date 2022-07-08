// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/ulikunitz/xz"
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
func TestHandlers(t *testing.T) {
	t.Parallel()
	content := "this is the content"
	gsa := &archiveServer{
		gsClient: fakeGSClient{
			objects: map[string]*fakeGSObject{
				"bucket/path/to/file": {
					exists: true,
					attrs: &storage.ObjectAttrs{
						Size:        int64(len(content)),
						ContentType: "text",
						MD5:         []byte(content),
						CRC32C:      uint32(1984),
					},
					content: content,
				},
			},
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/download/", gsa.downloadHandler)
	s := httptest.NewServer(mux)
	defer s.Close()
	res, err := http.Get(fmt.Sprintf("%s%s", s.URL, "/download/bucket/path/to/file"))
	if err != nil {
		t.Errorf("expect nil, but got %s", err)
	}
	if res.StatusCode != 200 {
		t.Errorf("Status code expect %d but got %d ", 200, res.StatusCode)
	}
	if res.ContentLength != int64(len(content)) {
		t.Errorf("Content length expect %d but got %d ", 99, res.ContentLength)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("err expect nil but got %s", err.Error())
	}
	if b := string(body); b != "this is the content" {
		t.Errorf("Body expect `this is the content` but got %s", b)
	}

	res, err = http.Get(fmt.Sprintf("%s%s", s.URL, "/download/wrong-bucket/path/to/file"))
	if res.StatusCode != 404 {
		t.Errorf("Status code expect %d but got %d ", 404, res.StatusCode)
	}

}

func TestExtracHandler(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"f1.txt": "this is file1",
		"f2.txt": "this is file2",
		"f3.txt": "this is file3",
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	defer tw.Close()
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0600,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Errorf("error writing header: %s", err)
			return
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Errorf("error writing content: %s", err)
			return
		}
	}

	objects := map[string]*fakeGSObject{
		"bucket2/extract.tar": {
			exists: true,
			attrs: &storage.ObjectAttrs{
				Size:        int64(len(buf.String())),
				ContentType: "tar",
			},
			content: buf.String(),
		},
	}
	gsa := &archiveServer{
		gsClient: fakeGSClient{
			objects: objects,
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/extract/", gsa.extractHandler)
	mux.HandleFunc("/download/", gsa.downloadHandler)
	s := httptest.NewServer(mux)
	defer s.Close()
	gsa.cacheServerURL = s.URL
	res, err := http.Get(fmt.Sprintf("%s%s", s.URL, "/extract/bucket2/extract.tar?file=f1.txt"))
	if err != nil {
		t.Errorf("expect nil, but got %s", err)
	}
	if res.StatusCode != 200 {
		t.Errorf("Status code expect %d but got %d ", 200, res.StatusCode)
	}
	if res.ContentLength != int64(len(files["f1.txt"])) {
		t.Errorf("Content length expect %d but got %d ", int64(len(files["f1.txt"])), res.ContentLength)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("err expect nil but got %s", err.Error())
	}
	if b := string(body); b != files["f1.txt"] {
		t.Errorf("Body expect `%s` but got %s", files["f1.txt"], b)
	}
}

func TestDecompressHandler(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"f1.txt": "this is file1",
		"f2.txt": "this is file2",
	}
	var buf, buf2 bytes.Buffer
	zw := gzip.NewWriter(&buf)
	defer zw.Close()
	zw.Name = "f1.txt"
	if _, err := zw.Write([]byte(files["f1.txt"])); err != nil {
		t.Errorf("error writing content: %s", err)
		return
	}
	zw.Flush()
	xw, err := xz.NewWriter(&buf2)
	defer xw.Close()
	fmt.Fprintf(xw, files["f2.txt"])
	xw.Close()
	objects := map[string]*fakeGSObject{
		"bucket/f1.gz": {
			exists: true,
			attrs: &storage.ObjectAttrs{
				Size:        int64(len(buf.String())),
				ContentType: "gzip",
			},
			content: buf.String(),
		},
		"bucket/f2.xz": {
			exists: true,
			attrs: &storage.ObjectAttrs{
				Size:        int64(buf2.Len()),
				ContentType: "xz",
			},
			content: buf2.String(),
		},
	}

	gsa := &archiveServer{
		gsClient: fakeGSClient{
			objects: objects,
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/decompress/", gsa.decompressHandler)
	mux.HandleFunc("/download/", gsa.downloadHandler)
	s := httptest.NewServer(mux)
	defer s.Close()
	gsa.cacheServerURL = s.URL
	res, err := http.Get(fmt.Sprintf("%s%s", s.URL, "/decompress/bucket/f1.gz"))
	if err != nil {
		t.Errorf("expect nil, but got %s", err)
	}
	if res.StatusCode != 200 {
		t.Errorf("Status code expect %d but got %d ", 200, res.StatusCode)
	}
	// TODO didn't set content-length in decompress. Why does it have the length?
	if res.ContentLength != int64(len(files["f1.txt"])) {
		t.Errorf("Content length expect %d but got %d ", int64(len(files["f1.txt"])), res.ContentLength)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("err expect nil but got %s", err.Error())
	}
	if b := string(body); b != files["f1.txt"] {
		t.Errorf("Body expect `%s` but got %s", files["f1.txt"], b)
	}
	res, err = http.Get(fmt.Sprintf("%s%s", s.URL, "/decompress/bucket/f2.xz"))
	if err != nil {
		t.Errorf("expect nil, but got %s", err)
	}
	if res.StatusCode != 200 {
		t.Errorf("Status code expect %d but got %d ", 200, res.StatusCode)
	}
	if res.ContentLength != int64(len(files["f2.txt"])) {
		t.Errorf("Content length expect %d but got %d ", int64(len(files["f2.txt"])), res.ContentLength)
	}
	defer res.Body.Close()
	body, err = io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("err expect nil but got %s", err.Error())
	}
	if b := string(body); b != files["f2.txt"] {
		t.Errorf("Body expect `%s` but got %s", files["f2.txt"], b)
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
	bucket, object, err := gsa.parseURL("/download/bucket/path/to/file")
	if err != nil {
		t.Errorf("expect 'nil' but got err: '%s'", err)
	}
	if bucket != "bucket" {
		t.Errorf("bucket expect 'bucket' but got '%s'", bucket)
	}
	if object != "path/to/file" {
		t.Errorf("object expect 'path/to/file' but got '%s'", object)
	}

	_, _, err = gsa.parseURL("/download/bucket")
	if err == nil || err.Error() != "invalid url" {
		t.Errorf("expect 'invalid_url' error but got '%s'", err)
	}

	_, _, err = gsa.parseURL("/download/")
	if err == nil || err.Error() != "invalid url" {
		t.Errorf("expect 'invalid_url' error but got '%s'", err)
	}

	_, _, err = gsa.parseURL("/download//path/to/file")
	if err == nil || err.Error() != "bucket cannot be empty" {
		t.Errorf("expect 'bucket cannot be empty' error but got '%s'", err)
	}
	_, _, err = gsa.parseURL("/download/bucket/")
	if err == nil || err.Error() != "object cannot be empty" {
		t.Errorf("expect 'object cannot be empty' error but got '%s'", err)
	}
}
