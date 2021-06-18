// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"reflect"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
)

// UnmarshalBBRecord takes a bigquery.Value and returns a parsed Skylab test result.
// If the message is empty, successfully return nothing.
func UnmarshalBBRecord(msg bigquery.Value) (*skylab_test_runner.Result, error) {
	if msg == nil {
		return nil, nil
	}
	m, ok := msg.(string)
	if !ok {
		return nil, fmt.Errorf("message must be string not %q", reflect.TypeOf(msg))
	}
	compressed, err := base64.StdEncoding.DecodeString(m)
	if err != nil {
		return nil, err
	}
	reader, err := zlib.NewReader(bytes.NewBuffer(compressed))
	var encoded bytes.Buffer
	encoded.ReadFrom(reader)
	var result skylab_test_runner.Result
	if err := proto.Unmarshal(encoded.Bytes(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// MarshalBBRecord takes a Skylab test runner result and encodes it as a base64-encoded string
// containing a compressed proto.
func marshalBBRecord(res *skylab_test_runner.Result) (string, error) {
	if res == nil {
		return "", errors.New("SerializeBBRecord: res cannot be nil")
	}
	protoBytes, err := proto.Marshal(res)
	if err != nil {
		return "", err
	}
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	writer.Write(protoBytes)
	writer.Close()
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
