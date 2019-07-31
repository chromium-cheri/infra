// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"os"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
)

const (
	hostInfoSubDir     = "host_info_store"
	hostInfoFileSuffix = ".store"
)

// readRequests reads a request as a proto from inFile.
func readRequest(inFile string, request proto.Message) error {
	r, err := os.Open(inFile)
	if err != nil {
		return errors.Annotate(err, "read request").Err()
	}
	defer r.Close()

	unmarshaler := jsonpb.Unmarshaler{AllowUnknownFields: true}
	if err := unmarshaler.Unmarshal(r, request); err != nil {
		return errors.Annotate(err, "read request").Err()
	}
	return nil
}

// writeJSONPb writes response as JSON encoded protobuf to outFile.
func writeJSONPb(outFile string, response proto.Message) error {
	w, err := os.Create(outFile)
	if err != nil {
		return errors.Annotate(err, "write response").Err()
	}
	defer w.Close()

	marshaler := jsonpb.Marshaler{}
	if err := marshaler.Marshal(w, response); err != nil {
		return errors.Annotate(err, "write response").Err()
	}
	return nil
}
