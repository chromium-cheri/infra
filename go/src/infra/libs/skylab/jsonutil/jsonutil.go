// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jsonutil

import (
	"encoding/json"
	"fmt"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// ParseJSONProto takes an input string and a proto message indicating the type of message
// and parses either a single object or an array of objects. It always returns an array, which
// will be a singleton array if exactly one item was passed.
//
// The parameter msg belongs to us. ParseJSONProto may modify it arbitrarily.
func ParseJSONProto(in []byte, msg proto.Message) ([]proto.Message, error) {
	if msg == nil {
		return nil, fmt.Errorf("parse json proto: message cannot be nil")
	}

	if isProbablyArray(in) {
		rawItems, err := SegmentJSONArray(in)
		if err != nil {
			return nil, errors.Annotate(err, "parse json proto").Err()
		}
		out := []proto.Message{}
		for _, item := range rawItems {
			err := protojson.Unmarshal(item, msg)
			if err != nil {
				panic(fmt.Sprintf("parse json proto: %q should have round-tripped!", item))
			}
			out = append(out, msg)
		}
		return out, nil
	}

	err := protojson.Unmarshal(in, msg)
	if err != nil {
		return nil, err
	}
	return []proto.Message{proto.Clone(msg)}, nil
}

// SegmentJSONArray takes a string containing a JSON array and turns it into an array of its elements.
// The elements are re-serialized as JSON.
//
// The intent of this function is to enable users to take an array containing structured objects, break it up,
// and then parse the items manually.
func SegmentJSONArray(in []byte) ([][]byte, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("segment json array: input cannot be empty")
	}

	hopper, err := parseToArray(in)
	if err != nil {
		return nil, err
	}

	out := [][]byte{}
	for _, item := range hopper {
		b, err := json.Marshal(item)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// isProbablyArray returns true if and only if the given string contains the byte `[` prior to
// any occurrence of `{`.
func isProbablyArray(contents []byte) bool {
	for _, ch := range contents {
		switch ch {
		case '[':
			return true
		case '{':
			return false
		}
	}
	return false
}

// parse takes a string containing JSON and parses it.
func parse(msg []byte) (interface{}, error) {
	var out interface{}
	if err := json.Unmarshal(msg, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// parseToArray takes a string containing JSON and parses it. It returns a non-nil value
// if and only if the JSON value is "null" or there was an error in parsing the JSON data.
func parseToArray(msg []byte) ([]interface{}, error) {
	out, err := parse(msg)
	if err != nil {
		return nil, errors.Annotate(err, "parse to array").Err()
	}
	switch v := out.(type) {
	case []interface{}:
		return v, nil
	}
	return nil, fmt.Errorf("argument was not an array")
}
