// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jsonpb

import (
	"io"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"infra/cros/karte/internal/errors"
)

// MarshalIndentToString takes a proto message and marshals it to a string
// with a default level of indentation.
func MarshalIndentToString(m proto.Message) (string, error) {
	b, err := protojson.MarshalOptions{
		Indent: "  ",
	}.Marshal(m)
	if err != nil {
		return "", errors.Annotate(err, "jsonpb: marshal indent to string").Err()
	}
	return string(b), nil
}

// MarshalIndent takes a proto message and marshals with a default level of indentation.
func MarshalIndent(writer io.Writer, m proto.Message) error {
	b, err := protojson.MarshalOptions{
		Indent: "  ",
	}.Marshal(m)
	if err != nil {
		return errors.Annotate(err, "jsonpb: marshal indent").Err()
	}
	_, err = writer.Write(b)
	if err != nil {
		return errors.Annotate(err, "jsonpb: marshal indent: write").Err()
	}
	return nil
}
