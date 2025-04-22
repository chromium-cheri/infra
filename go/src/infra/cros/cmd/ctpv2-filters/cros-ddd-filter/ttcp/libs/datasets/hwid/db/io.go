// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package db

import (
	"log"
	"runtime/debug"
)

func checkOrFatal(err error, context string) {
	if err != nil {
		log.Println(debug.Stack())
		log.Println("Unexpected error while ", context, ":", err)
	}
}

func cast_to_string(data interface{}) string {
	if data == nil {
		return ""
	} else {
		return data.(string)
	}
}

func castToMapIntString(data map[interface{}]interface{}) map[int]string {
	result := map[int]string{}
	for k, v := range data {
		result[k.(int)] = v.(string)
	}
	return result
}

func castToArrayInt(data []interface{}) []int {
	result := []int{}
	for _, v := range data {
		result = append(result, v.(int))
	}
	return result
}

func castToStringArray(data interface{}) []string {
	switch data.(type) {
	case nil:
		return []string{}
	case string:
		return []string{data.(string)}
	case []interface{}:

		data_slice := data.([]interface{})
		result := []string{}
		for _, v := range data_slice {
			result = append(result, v.(string))
		}
		return result
	default:
		debug.PrintStack()
		log.Fatal("Can't convert value to []string. Value received:", data)
	}
	return []string{}
}

func castToStringStringMap(data map[string]interface{}) map[string]string {
	result := map[string]string{}
	for k, v := range data {
		result[k] = v.(string)
	}
	return result
}
