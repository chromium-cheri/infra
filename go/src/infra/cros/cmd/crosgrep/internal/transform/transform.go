// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

// The transform package contains transformations to and from encoded data
// that CrosGrep encounters. For example, the Skylab Test Output proto is
// compressed and stored in as a string in a BigQuery table and therefore
// requires some work to extract.
//
// This package only contains data transformations that are side-effect
// free and can be done without consulting any external data sources.

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/common/errors"
)

// UnmarshalBBRecord takes a bigquery.Value and returns a parsed Skylab test result.
// If the message is empty, successfully return nothing.
func UnmarshalBBRecord(encodedData string) (*skylab_test_runner.Result, error) {
	compressed, err := base64.StdEncoding.DecodeString(encodedData)
	if err != nil {
		return nil, errors.Annotate(err, "decode from base64").Err()
	}
	reader, err := zlib.NewReader(bytes.NewBuffer(compressed))
	if err != nil {
		return nil, errors.Annotate(err, "create zlib reader").Err()
	}
	var encoded bytes.Buffer
	encoded.ReadFrom(reader)
	var result skylab_test_runner.Result
	if err := proto.Unmarshal(encoded.Bytes(), &result); err != nil {
		return nil, errors.Annotate(err, "unmarshal record").Err()
	}
	return &result, nil
}

// MarshalBBRecord takes a Skylab test runner result and encodes it as a base64-encoded string
// containing a compressed proto.
func marshalBBRecord(testRunnerResult *skylab_test_runner.Result) (string, error) {
	if testRunnerResult == nil {
		return "", errors.New("SerializeBBRecord: res cannot be nil")
	}
	protoBytes, err := proto.Marshal(testRunnerResult)
	if err != nil {
		return "", errors.Annotate(err, "writing proto").Err()
	}
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	if err := writer.Write(protoBytes); err != nil {
		panic("Writing to in-memory buffer should not fail!")
	}
	if err := writer.Close(); err != nil {
		panic("Closing in-memory buffer should not fail!")
	}
	encodedString := base64.StdEncoding.EncodeToString(compressed.Bytes())
	return encodedString, nil
}

var bbRecordMarshaler = &jsonpb.Marshaler{
	Indent: "    ",
}

// JSONEncodeBBRecord takes a Skylab test runner result and encodes it as JSON.
func JSONEncodeBBRecord(res *skylab_test_runner.Result) (string, error) {
	msg, err := bbRecordMarshaler.MarshalToString(res)
	if err != nil {
		return "", err
	}
	return msg, nil
}

// ExtractGSURL is a convenience method that extracts the Google storage root URL
// from a skylab test runner result.
func ExtractGSURL(res *skylab_test_runner.Result) (string, error) {
	if res == nil {
		return "", errors.New("ExtractGSUrl: res cannot be nil")
	}
	return res.GetLogData().GetGsUrl(), nil
}

// ExtractStainlessURL is a convenience method that extracts the Stainless URL
// from a skylab test runner result.
func ExtractStainlessURL(res *skylab_test_runner.Result) (string, error) {
	if res == nil {
		return "", errors.New("ExtractGSUrl: res cannot be nil")
	}
	return res.GetLogData().GetStainlessUrl(), nil
}
