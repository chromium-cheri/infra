// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testingtools

import (
	"reflect"
	"testing"
)

// Equivalent assertion, with the following properties:
// - If the expected value is equivalent to the computed value, the computed value is also equivalent to the expected value.
// - Two pointers are Equivalent when they are same type and point to equivalent values.
// - A nil pointer is Equivalent to the nil value
// - Two basic values are Equivalent when they are of the same type and value
// - Two structures are Equivalent when they are of the same type and all the fields hold values that are Equivalent between the to structures.
func Equivalent(t testing.TB, expected interface{}, computed interface{}) {
	expectedValue := reflect.ValueOf(expected)
	computedValue := reflect.ValueOf(computed)
	if expectedValue.Kind() == reflect.Ptr {
		if computedValue.Kind() != reflect.Ptr {
			t.Errorf("The expected value is a pointer and the computed value is not.")
			return
		}
		if expectedValue.IsNil() {
			if !computedValue.IsNil() {
				t.Errorf("The expected value is nil and the computed value is not.")
				return
			}
		} else {
			if computedValue.IsNil() {
				t.Errorf("The expected value is not nil and the computed value is.")
				return
			}
		}
		if !reflect.DeepEqual(expectedValue.Elem(), computedValue.Elem()) {
			t.Errorf("The expected value and computed value are both pointers but do not point to the same object.")
			return
		}
	}
	expectedType := expectedValue.Kind()
	computedType := computedValue.Kind()
	if expectedType != computedType {
		t.Errorf("The expected value is of kind different type than the computed value.\n   Expected type:%s\n   Computed type:%s", expectedType, computedType)
		return
	}
	if !reflect.DeepEqual(expected, computed) {
		t.Errorf("The expected value and the computed value are not equivalent.\n   Expected type:%s\n   Computed type:%s", expectedValue, computedValue)
		return
	}
}
