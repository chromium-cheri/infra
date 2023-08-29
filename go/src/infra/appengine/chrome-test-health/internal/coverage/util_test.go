// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"errors"
	"testing"

	structpb "github.com/golang/protobuf/ptypes/struct"
	. "github.com/smartystreets/goconvey/convey"
)

func compressString(str string) (string, []byte) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write([]byte(str))
	w.Close()

	compressedWellFormedBytes := b.Bytes()

	return str, compressedWellFormedBytes
}

func getFakeCompressedString() (string, []byte) {
	return compressString(`{"name":"foo","type":"foo1"}`)
}

func getFakeCompressedStringWithInvalidJson() (string, []byte) {
	return compressString(`{"name":"foo","type":"foo1"`)
}

func TestDataTypeValidity(t *testing.T) {
	t.Parallel()
	Convey(`Should return boolean for correct/incorrect DataType`, t, func() {
		Convey(`Invalid dataType`, func() {
			isValid := isValidDataType("directories")
			So(isValid, ShouldBeFalse)
		})

		Convey(`DataType is "dirs"`, func() {
			isValid := isValidDataType("dirs")
			So(isValid, ShouldBeTrue)
		})

		Convey(`DataType is "components"`, func() {
			isValid := isValidDataType("components")
			So(isValid, ShouldBeTrue)
		})

		Convey(`DataType is "files"`, func() {
			isValid := isValidDataType("files")
			So(isValid, ShouldBeTrue)
		})
	})
}

func TestGetPathRootAndSeparatorFromDataType(t *testing.T) {
	t.Parallel()
	Convey(`Should get root path and separator given the dataType`, t, func() {
		Convey(`Invalid dataType`, func() {
			pathRoot, separator, err := getPathRootAndSeparatorFromDataType("directories")
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, errors.New("DataType is invalid. Valid options are dirs, components or files."))
			So(pathRoot, ShouldEqual, "")
			So(separator, ShouldEqual, "")
		})

		Convey(`DataType is "dirs"`, func() {
			pathRoot, separator, err := getPathRootAndSeparatorFromDataType("dirs")
			So(err, ShouldBeNil)
			So(pathRoot, ShouldEqual, "//")
			So(separator, ShouldEqual, "/")
		})

		Convey(`DataType is "components"`, func() {
			pathRoot, separator, err := getPathRootAndSeparatorFromDataType("components")
			So(err, ShouldBeNil)
			So(pathRoot, ShouldEqual, ">>")
			So(separator, ShouldEqual, ">")
		})

		Convey(`DataType is "files"`, func() {
			pathRoot, separator, err := getPathRootAndSeparatorFromDataType("files")
			So(err, ShouldBeNil)
			So(pathRoot, ShouldEqual, "//")
			So(separator, ShouldEqual, "/")
		})
	})
}

func TestGetMetricsBasedOnCoverageTool(t *testing.T) {
	t.Parallel()
	Convey(`Should return the allowed metrics and it's description given the coverage tool`, t, func() {
		Convey(`Invalid coverage tool`, func() {
			metrics, err := getMetricsBasedOnCoverageTool("clank")
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, errors.New("Invalid Coverage tool. Allowed values are clang, v8 or jacoco"))
			So(metrics, ShouldBeNil)
		})

		Convey(`Coverage tool is "v8"`, func() {
			metrics, err := getMetricsBasedOnCoverageTool("v8")
			So(err, ShouldBeNil)
			So(metrics, ShouldNotBeNil)
			So(len(metrics), ShouldEqual, 1)
			So(metrics[0].Name, ShouldEqual, "line")
			So(metrics[0].Detail, ShouldEqual, METRIC_DETAILS["line"])
		})

		Convey(`Coverage tool is "jacoco"`, func() {
			metrics, err := getMetricsBasedOnCoverageTool("jacoco")
			So(err, ShouldBeNil)
			So(metrics, ShouldNotBeNil)
			So(len(metrics), ShouldEqual, 2)
			So(metrics[0].Name, ShouldEqual, "line")
			So(metrics[0].Detail, ShouldEqual, METRIC_DETAILS["line"])
			So(metrics[1].Name, ShouldEqual, "branch")
			So(metrics[1].Detail, ShouldEqual, METRIC_DETAILS["branch"])
		})
	})
}

func TestGetNameToPathSeparator(t *testing.T) {
	t.Parallel()
	Convey(`Should get name to their corresponding paths`, t, func() {
		Convey(`Invalid dataType`, func() {
			pathParts, err := getNameToPathSeparator("//foo/foo1/foo2/foo3", "directories")
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, errors.New("DataType is invalid. Valid options are dirs, components or files."))
			So(pathParts, ShouldBeNil)
		})

		Convey(`DataType is dirs`, func() {
			pathParts, err := getNameToPathSeparator("//foo/foo1/", "dirs")
			So(err, ShouldBeNil)
			So(pathParts, ShouldNotBeNil)
			So(len(pathParts), ShouldEqual, 3)
			So(pathParts[0].Name, ShouldEqual, "//")
			So(pathParts[0].Path, ShouldEqual, "//")
			So(pathParts[1].Name, ShouldEqual, "foo/")
			So(pathParts[1].Path, ShouldEqual, "//foo/")
			So(pathParts[2].Name, ShouldEqual, "foo1/")
			So(pathParts[2].Path, ShouldEqual, "//foo/foo1/")
		})

		Convey(`DataType is dirs with default root`, func() {
			pathParts, err := getNameToPathSeparator("//", "dirs")
			So(err, ShouldBeNil)
			So(pathParts, ShouldNotBeNil)
			So(len(pathParts), ShouldEqual, 1)
			So(pathParts[0].Name, ShouldEqual, "//")
			So(pathParts[0].Path, ShouldEqual, "//")
		})

		Convey(`DataType is components`, func() {
			pathParts, err := getNameToPathSeparator("foo>foo1", "components")
			So(err, ShouldBeNil)
			So(pathParts, ShouldNotBeNil)
			So(len(pathParts), ShouldEqual, 2)
			So(pathParts[0].Name, ShouldEqual, "All>>")
			So(pathParts[0].Path, ShouldEqual, ">>")
			So(pathParts[1].Name, ShouldEqual, "foo>foo1")
			So(pathParts[1].Path, ShouldEqual, "foo>foo1")
		})

		Convey(`DataType is components with default root`, func() {
			pathParts, err := getNameToPathSeparator(">>", "components")
			So(err, ShouldBeNil)
			So(pathParts, ShouldNotBeNil)
			So(len(pathParts), ShouldEqual, 1)
			So(pathParts[0].Name, ShouldEqual, "All>>")
			So(pathParts[0].Path, ShouldEqual, ">>")
		})

		Convey(`DataType is files`, func() {
			pathParts, err := getNameToPathSeparator("//foo/foo1/foo2.cc", "files")
			So(err, ShouldBeNil)
			So(pathParts, ShouldNotBeNil)
			So(len(pathParts), ShouldEqual, 4)
			So(pathParts[0].Name, ShouldEqual, "//")
			So(pathParts[0].Path, ShouldEqual, "//")
			So(pathParts[1].Name, ShouldEqual, "foo/")
			So(pathParts[1].Path, ShouldEqual, "//foo/")
			So(pathParts[2].Name, ShouldEqual, "foo1/")
			So(pathParts[2].Path, ShouldEqual, "//foo/foo1/")
			So(pathParts[3].Name, ShouldEqual, "foo2.cc")
			So(pathParts[3].Path, ShouldEqual, "//foo/foo1/foo2.cc")
		})
	})
}

func TestGetStructFromCompressedData(t *testing.T) {
	t.Parallel()

	Convey(`Should be able to return decompressed data`, t, func() {
		Convey(`Not compressed in correct format`, func() {
			compressedMalformedData := []byte("malformed data")
			st := structpb.Struct{}
			err := getStructFromCompressedData(compressedMalformedData, &st)
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, errors.New("Unable to decompress data"))
		})
		Convey(`Compressed in correct format but invalid json`, func() {
			_, compressedInvalidJsonData := getFakeCompressedStringWithInvalidJson()
			st := structpb.Struct{}
			err := getStructFromCompressedData(compressedInvalidJsonData, &st)
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, errors.New("Unable to decompress data: json unmarshal error"))
		})
		Convey(`Well formed data`, func() {
			str, compressedWellFormedData := getFakeCompressedString()
			st := structpb.Struct{}
			err := getStructFromCompressedData(compressedWellFormedData, &st)
			jsonStr, _ := json.Marshal(st.Fields)
			So(err, ShouldBeNil)
			So(string(jsonStr), ShouldResemble, str)
		})
	})
}
