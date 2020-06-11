// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io/ioutil"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	structpb "github.com/golang/protobuf/ptypes/struct"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/common/errors"
)

func structPBToRequest(from *structpb.Value) (*test_platform.Request, error) {
	m := jsonpb.Marshaler{}
	json, err := m.MarshalToString(from)
	if err != nil {
		return nil, errors.Annotate(err, "structPBToExecuteRequest").Err()
	}
	request := &test_platform.Request{}
	if err := jsonpb.UnmarshalString(json, request); err != nil {
		return nil, errors.Annotate(err, "structPBToExecuteRequest").Err()
	}
	return request, nil
}

func structPBToRequests(from *structpb.Value) (map[string]*test_platform.Request, error) {
	requests := make(map[string]*test_platform.Request)
	m, err := structPBStructToMap(from)
	if err != nil {
		return nil, errors.Annotate(err, "struct PB to requests").Err()
	}
	for k, v := range m {
		r, err := structPBToRequest(v)
		if err != nil {
			return nil, errors.Annotate(err, "struct PB to requests").Err()
		}
		requests[k] = r
	}
	return requests, nil
}

func structPBStructToMap(from *structpb.Value) (map[string]*structpb.Value, error) {
	switch m := from.Kind.(type) {
	case *structpb.Value_StructValue:
		if m.StructValue == nil {
			return nil, errors.Reason("struct has no fields").Err()
		}
		return m.StructValue.Fields, nil
	default:
		return nil, errors.Reason("not a Struct type").Err()
	}
}

func compressedPBToExecuteResponses(from string) (*steps.ExecuteResponses, error) {
	if from == "" {
		return nil, nil
	}
	bs, err := base64.StdEncoding.DecodeString(from)
	if err != nil {
		return nil, errors.Annotate(err, "compressedPBToExecuteResponses").Err()
	}
	reader, err := zlib.NewReader(bytes.NewReader(bs))
	if err != nil {
		return nil, errors.Annotate(err, "compressedPBToExecuteResponses").Err()
	}
	bs, err = ioutil.ReadAll(reader)
	if err != nil {
		return nil, errors.Annotate(err, "compressedPBToExecuteResponses").Err()
	}
	resp, err := binPBToExecuteResponses(bs)
	if err != nil {
		return nil, errors.Annotate(err, "compressedPBToExecuteResponses").Err()
	}
	return resp, nil
}

func binPBToExecuteResponses(from []byte) (*steps.ExecuteResponses, error) {
	response := &steps.ExecuteResponses{}
	if err := proto.Unmarshal(from, response); err != nil {
		return nil, errors.Annotate(err, "binPBToExecuteResponses").Err()
	}
	return response, nil
}
