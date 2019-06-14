// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testutils

import (
	"fmt"
	"os"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
)

// WriteProtoJSONOrDie writes a protobuf encoded as JSON to a file.
//
// This function panics on error.
func WriteProtoJSONOrDie(f string, pb proto.Message) {
	w, err := os.Create(f)
	if err != nil {
		panic(fmt.Sprintf("write proto: %s", err))
	}
	defer w.Close()
	m := jsonpb.Marshaler{}
	if err := m.Marshal(w, pb); err != nil {
		panic(fmt.Sprintf("write proto: %s", err))
	}
}

// ReadProtoJSON reads a protobuf from a file.
func ReadProtoJSON(f string, pb proto.Message) error {
	r, err := os.Open(f)
	if err != nil {
		return errors.Annotate(err, "read proto").Err()
	}
	defer r.Close()
	u := jsonpb.Unmarshaler{AllowUnknownFields: true}
	if err := u.Unmarshal(r, pb); err != nil {
		return errors.Annotate(err, "read proto").Err()
	}
	return nil
}
