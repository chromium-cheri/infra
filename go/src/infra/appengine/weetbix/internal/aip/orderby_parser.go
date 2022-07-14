// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package aip

import (
	"fmt"
	"regexp"
	"strings"
)

// This file contains a parser for AIP-132 order_by values.
// https://google.aip.dev/132

type OrderBy struct {
	// The name of the column/field. This is the externally-visible name
	// of the column.
	Name       string
	Descending bool
}

var columnOrderRE = regexp.MustCompile(`^ *(\w+(?:\.\w+)*) *( desc)? *$`)

func ParseOrderBy(orderby string) ([]OrderBy, error) {
	if strings.TrimSpace(orderby) == "" {
		return nil, nil
	}

	columnOrder := strings.Split(orderby, ",")
	result := make([]OrderBy, 0, len(columnOrder))
	for _, co := range columnOrder {
		parts := columnOrderRE.FindStringSubmatch(co)
		if parts == nil {
			return nil, fmt.Errorf("invalid ordering %q", co)
		}

		result = append(result, OrderBy{
			Name:       parts[1],
			Descending: parts[2] == " desc",
		})
	}
	return result, nil
}
