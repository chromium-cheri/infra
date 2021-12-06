// Copyright 2021 The Chromium OS Authors. All rights reserved.  Use
// of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"

	"reflect"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/tlw"
)

const (
	// This constant controls whether we permit the lookup of Dut
	// attributes by name to be case sensitive or not.
	ignoreCase = true
)

// DutAttribute extracts and returns value of the field indicated by
// fieldName as a string. This function returns an error if the type
// of the field mentioned by fieldName is not a string.
func DutAttributeAsString(ctx context.Context, dut *tlw.Dut, fieldName string) (string, error) {
	dutValue := reflect.Indirect(reflect.ValueOf(dut))
	switch dutValue.Kind() {
	case reflect.Invalid:
		return "", errors.Reason("dut attribute as string: dut pointer is nil").Err()
	case reflect.Struct:
		dutType := dutValue.Type()
		for i := 0; i < dutType.NumField(); i++ {
			field := dutType.Field(i)
			if field.Type.Kind() == reflect.String && areEqualStrings(field.Name, fieldName, ignoreCase) {
				return strings.TrimSpace(dutValue.FieldByName(field.Name).String()), nil
			}
		}
		return "", errors.Reason("dut attribute as string: field with name %s does not exist in the Dut structure", fieldName).Err()
	default:
		return "", errors.Reason("dut attribute as string: passed argument is not a structure").Err()
	}
}

// areEqualStrings checks whether or not the passed argument strings
// are equal. The parameter ignoreCase controls whether the case of
// strings can be ignored in this comparison.
func areEqualStrings(s1, s2 string, ignoreCase bool) bool {
	s1 = strings.TrimSpace(s1)
	s2 = strings.TrimSpace(s2)
	if ignoreCase {
		return strings.EqualFold(s1, s2)
	}
	return s1 == s2
}
