// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package main

import (
	"encoding/base64"
	//	"encoding/binary"
	"net/http/httptest"
	"testing"

	"cloud.google.com/go/storage"
	. "github.com/smartystreets/goconvey/convey"
)

func TestWriteToHeader(t *testing.T) {
	Convey("WriteToHeader", t, func() {
		gsa := &archiveServer{
			gsClient: newFakeClient(),
		}
		Convey("Check1", func() {
			objAttrs := &storage.ObjectAttrs{
				ContentType: "fake-type",
				Size:        2048,
				MD5:         []byte("hi there"),
				CRC32C:      uint32(123),
			}
			w := httptest.NewRecorder()
			gsa.writeToHeader(objAttrs, w)
			So(w.Header().Get("Content-Type"), ShouldEqual, "fake-type")
			So(w.Header().Get("Content-Length"), ShouldEqual, "2048")
			So(w.Header().Get("Accept-Ranges"), ShouldEqual, "bytes")
			So(w.Header().Get("Content-Hash-MD5"), ShouldEqual, base64.StdEncoding.EncodeToString([]byte("hi there")))
			So(w.Header().Get("Content-Hash-CRC32C"), ShouldEqual, gsa.convertCRC32CToString(123))
		})
	})
}

func TestParseRange(t *testing.T) {
	Convey("parseRange", t, func() {
		gsa := &archiveServer{}
		Convey("Check good format", func() {
			lo, hi, err := gsa.parseRange("bytes=0-111")
			So(err, ShouldBeNil)
			So(lo, ShouldEqual, 0)
			So(hi, ShouldEqual, 111)
		})
		Convey("Check bad prefix", func() {
			_, _, err := gsa.parseRange("byte=0-111")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid range format")
		})
		Convey("Check bad lower value", func() {
			_, _, err := gsa.parseRange("bytes=0.99-111")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid lower value")
		})
		Convey("Check bad upper value", func() {
			_, _, err := gsa.parseRange("bytes=1-abc")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid upper value")
		})
		Convey("Check lower > upper", func() {
			_, _, err := gsa.parseRange("bytes=10-0")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid lower, upper values")
		})
	})
}
func TestParseURL(t *testing.T) {
	Convey("parseURL", t, func() {
		gsa := &archiveServer{}
		Convey("Check good format", func() {
			action, bucket, object, err := gsa.parseURL("/download/bucket/path/to/file")
			So(err, ShouldBeNil)
			So(action, ShouldEqual, "download")
			So(bucket, ShouldEqual, "bucket")
			So(object, ShouldEqual, "path/to/file")
		})
		Convey("Check missing object", func() {
			_, _, _, err := gsa.parseURL("/download/bucket")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid url")
		})
		Convey("Check invalid url", func() {
			_, _, _, err := gsa.parseURL("/download/")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid url")
		})
		Convey("Check invalid action", func() {
			_, _, _, err := gsa.parseURL("/upload/bucket/path/to/file")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "invalid action: upload")
		})
		Convey("Check empty bucket", func() {
			_, _, _, err := gsa.parseURL("/download//path/to/file")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "bucket cannot be empty")
		})
		Convey("Check empty object", func() {
			_, _, _, err := gsa.parseURL("/download/bucket/")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldEqual, "object cannot be empty")
		})
	})
}
