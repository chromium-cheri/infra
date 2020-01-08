// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package validateconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"unicode/utf8"

	"github.com/golang/protobuf/jsonpb"

	// "go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	// "go.chromium.org/chromiumos/infra/proto/go/device"
	sv "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
)

var unmarshaller = jsonpb.Unmarshaler{AllowUnknownFields: false}

const (
	// File doesn't exist.
	nonexistent = iota
	// File has length zero.
	lenzero = iota
	// File has non-zero length but isn't valid UTF-8.
	nontrivial = iota
	// File is in utf-8 but isn't valid JSON.
	inUTF8 = iota
	// File is valid JSON but doesn't conform to schema.
	isJSON = iota
	// File conforms to schema.
	fitsSchema = iota
)

// Result is the result of inspecting a given file.
// A result is kind of like a pipeline. A file that is ill-formed with respect to a given
// criterion might be well-formed with respect to lower-level criteria.
type Result struct {
	level int8
}

// FileNotFound indicates that a given file does not exist or is not readable.
// For example, a directory is not a readable file.
const FileNotFound = "File does not exist"

// FileLenZero indicates that a file has length zero. This exceptional condition is special-cased because
// many weird files like /dev/null have length zero.
const FileLenZero = "File unexpectedly has length zero"

// FileNotUTF8 indicates that a file was found but is not valid UTF-8 and therefore not valid JSON either.
const FileNotUTF8 = "File is not valid UTF-8"

// FileNotJSON indicates that a file is not valid JSON.
const FileNotJSON = "File is not valid JSON"

// FileNotStableVersionProto indicates that a file does not conform to the lab_station.stable_versions proto schema.
// Not every file satisfying the schema is well-formed, but all files failing to satisfy the schema are definitely ill-formed.
const FileNotStableVersionProto = "File does not conform to stable_version proto"

// FileWellFormed indicates that that the given file is not malformed in any of the ways
// that the tool checks.
const FileWellFormed = "File appears to be a valid stable version config file."

// ToString produces a user-facing message describing what's wrong with the
// given stable_versions.cfg file as specifically as possible.
func (r *Result) ToString() string {
	if r == nil {
		return ""
	}
	switch r.level {
	case nonexistent:
		return FileNotFound
	case lenzero:
		return FileLenZero
	case nontrivial:
		return FileNotUTF8
	case inUTF8:
		return FileNotJSON
	case isJSON:
		return FileNotStableVersionProto
	case fitsSchema:
		return FileWellFormed
	}
	panic(fmt.Sprintf("Result::ToString: unhandled enumeration (%d)", r.level))
}

// IsGood returns true is the file does not contain any known defects.
// IsGood returns false if at least one defect has been identified.
func (r *Result) IsGood() bool {
	return r.level == fitsSchema
}

// InspectFile takes a path and determines what, if anything, is wrong with a stable_versions.cfg file.
func InspectFile(path string) *Result {
	buf, err := ioutil.ReadFile(path)
	if err != nil {
		return &Result{}
	}
	return InspectBuffer(buf)
}

// InspectBuffer takes file contents and determines what, if anything, is wrong with a stable_versions.cfg file.
func InspectBuffer(contents []byte) *Result {
	if len(contents) == 0 {
		return &Result{lenzero}
	}
	if !utf8.ValidString(string(contents)) {
		return &Result{nontrivial}
	}
	if !isValidJSON(contents) {
		return &Result{inUTF8}
	}
	if _, err := parseStableVersions(contents); err != nil {
		return &Result{isJSON}
	}
	return &Result{fitsSchema}
}

// InspectString takes file contents and determines what, if anything, is wrong with a stable_versions.cfg file.
func InspectString(contents string) *Result {
	return InspectBuffer([]byte(contents))
}

// isValidJSON determines whether a byte array contains valid JSON or not.
// This is used to give informative error messages if a non-JSON file is
// passed to ./stable_version2 validate-config .
func isValidJSON(contents []byte) bool {
	var sink json.RawMessage
	if err := json.Unmarshal(contents, &sink); err != nil {
		return false
	}
	return true
}

// parseStableVersions takes a byte array and attempts to parse a stable version
// proto file out of it.
func parseStableVersions(contents []byte) (*sv.StableVersions, error) {
	var allSV sv.StableVersions
	if err := unmarshaller.Unmarshal(bytes.NewReader(contents), &allSV); err != nil {
		return nil, err
	}
	return &allSV, nil
}
