// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/anypb"
)

// Inject implements the logic for which Dependency Injection is based on.
// Dependency injection is the process in which an incoming ProtoMessage can
// have a placeholder replaced with a value found within some provided
// map[string]interface{} which contains all the exposed values for dependency
// injection.
//
// Functionality:
// * Keys are split by "."
// * Keys should be camelCase
// * Keys can be a string or a number. Numbers would represent indexing an array.
// * If the injection_point is an array and the injectable is also an array of the same type, then it will override the array.
// * If the injection_point is an array and the injectable is not an array of the same type, then it will append into the array.
func Inject(receiver protoreflect.ProtoMessage, injection_point string, injectables map[string]interface{}, injection_key string) (err error) {
	// Convert receiver to Any to map[string]interface{}
	receiver_any, err := anypb.New(receiver)
	if err != nil {
		return
	}
	json_bytes, err := protojson.Marshal(receiver_any)
	if err != nil {
		return
	}
	var receiver_map map[string]interface{}
	err = json.Unmarshal(json_bytes, &receiver_map)
	if err != nil {
		return
	}

	// Catch invalid keys
	defer func() {
		if r := recover(); r != nil {
			err = r.(error)
		}
	}()
	// Retreive the injectable using the injection_key
	var injectable interface{} = injectables
	for _, key_part := range strings.Split(injection_key, ".") {
		if key_num, err := strconv.ParseInt(key_part, 10, 64); err == nil {
			injectable = TranslateSliceToInterface(injectable)
			injectable = injectable.([]interface{})[key_num]
		} else {
			injectable = injectable.(map[string]interface{})[key_part]
		}
	}

	// Isolate the injection_point and apply the injection
	var point interface{} = receiver_map
	injection_point_parts := strings.Split(injection_point, ".")
	for _, key_part := range injection_point_parts[0 : len(injection_point_parts)-1] {
		if key_num, err := strconv.ParseInt(key_part, 10, 64); err == nil {
			point = TranslateSliceToInterface(point)
			point = point.([]interface{})[key_num]
		} else {
			point = point.(map[string]interface{})[key_part]
		}
	}
	last_part := injection_point_parts[len(injection_point_parts)-1]
	if reflect.ValueOf(point.(map[string]interface{})[last_part]).Kind() == reflect.Slice {
		last_point := point.(map[string]interface{})[last_part]
		last_point = TranslateSliceToInterface(last_point)
		if reflect.ValueOf(last_point).Kind() == reflect.ValueOf(injectable).Kind() {
			point.(map[string]interface{})[last_part] = injectable
		} else {
			point.(map[string]interface{})[last_part] = append(last_point.([]interface{}), injectable)
		}
	} else {
		point.(map[string]interface{})[last_part] = injectable
	}

	post_injection_json_bytes, _ := json.Marshal(receiver_map)
	post_injection_any := anypb.Any{}
	err = protojson.Unmarshal(post_injection_json_bytes, &post_injection_any)
	if err != nil {
		return
	}

	err = post_injection_any.UnmarshalTo(receiver)
	if err != nil {
		return
	}

	log.Println(receiver)
	return
}

func TranslateSliceToInterface(slice interface{}) []interface{} {
	_type := reflect.ValueOf(slice)
	if _type.IsNil() {
		return nil
	}
	if _type.Kind() != reflect.Slice {
		panic(errors.New(fmt.Sprintf("Cannot translate %s objects to []interface{}", _type.Kind())))
	}

	result := make([]interface{}, _type.Len())
	for i := range result {
		result[i] = _type.Index(i).Interface()
	}

	return result
}
