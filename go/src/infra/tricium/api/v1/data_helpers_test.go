// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tricium

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetPathForDataType(t *testing.T) {
	Convey("Known data type has path", t, func() {
		d := &Data_GitFileDetails{}
		_, err := GetPathForDataType(d)
		So(err, ShouldBeNil)
	})

	Convey("Unknown data type returns an error", t, func() {
		_, err := GetPathForDataType("jkgdsjf")
		So(err, ShouldNotBeNil)
	})
}

func TestReadWriteFiles(t *testing.T) {
	// NB! This test uses the real filesystem.

	// Example content to read/write.
	details := &tricium.Data_GitFileDetails{
		Repository: "https://example.com/repo.git",
		Ref:        "refs/heads/master",
		Files: []*tricium.Data_File{
			{Path: "x/y/z.txt"},
			{Path: "x/y/z.png", IsBinary: true},
		},
	}
	files := &tricium.Data_Files{
		Files: []*tricium.Data_File{
			{Path: "x/y/z.txt"},
			{Path: "x/y/z.png", IsBinary: true},
		},
	}
	results := &tricium.Data_Results{
		Comments: []*tricium.Data_Comment{
			{Category: "Hello", Path: "x/y/z.txt", Message: "Hello"},
		},
	}

	dir, err := ioutil.TempDir("", "helpers_test")
	So(err, ShouldBeNil)
	defer os.RemoveAll(dir)

	Convey("Read with nothing to read results in error", t, func() {
		read := &tricium.Data_GitFileDetails{}
		So(ReadDataType(dir, read), ShouldNotBeNil)
		So(read, ShouldResemble, &tricium.Data_GitFileDetails{})
	})

	Convey("Read with invalid JSON results in error", t, func() {
		content := []byte("not valid json")
		name := filepath.Join(dir, "tmpfile")
		So(ioutil.WriteFile(name, content, 0666), ShouldBeNil)
		read := &tricium.Data_GitFileDetails{}
		So(ReadDataType(dir, read), ShouldNotBeNil)
		So(read, ShouldResemble, &tricium.Data_GitFileDetails{})
	})

	Convey("Read and write without error", t, func() {
		So(WriteDataType(dir, details), ShouldBeNil)
		read := &tricium.Data_GitFileDetails{}
		ReadDataType(dir, read)
		So(ReadDataType(dir, read), ShouldBeNil)
		So(read, ShouldResemble, details)
	})

	Convey("Read and write type helpers ", t, func() {
		So(WriteDataType(dir, details), ShouldBeNil)
	})
}
