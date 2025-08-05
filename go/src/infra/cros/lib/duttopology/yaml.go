// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package duttopology

import (
	"encoding/json"

	"github.com/golang/protobuf/proto"
	"google.golang.org/protobuf/encoding/protojson"
)

// yamlFriendlyPb converts a protobuf message into an object that, when converted into
// yaml, can easily be unmarshalled into the original protobuf. Without this,
// the golang field names will be mangled by the default yaml marshaller.
//
//	e.g. go from:
//	  * DeviceSerial -> deviceserial
//	to
//	  * DeviceSerial -> device_serial
func yamlFriendlyPb(m proto.Message) (any, error) {
	// If message is empty default to nil.
	if proto.Size(m) == 0 {
		return nil, nil
	}

	marshalOpts := protojson.MarshalOptions{
		// Optional, but helps keep marshalling in line with the rest of the testbed
		// .yaml file structs by switching to underscores vs camelCase.
		UseProtoNames: true,
	}

	// Convert to .json and then unmarshal into a new object whose fields will now
	// be marshalled
	asJson := marshalOpts.Format(proto.MessageV2(m))

	var res any
	if err := json.Unmarshal([]byte(asJson), &res); err != nil {
		return nil, err
	}
	return res, nil
}
