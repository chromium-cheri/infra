// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolver

import (
	"regexp"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"
)

const PlaceholderRegex = `\${[\w\d\-_]+}`

// Resolve replaces each instance of a placeholder with the corresponding
// value found within the provided lookup map.
func Resolve(dynamicUpdate *api.UserDefinedDynamicUpdate, lookup map[string]string) (*api.UserDefinedDynamicUpdate, error) {
	jsonBytes, err := protojson.Marshal(dynamicUpdate)
	if err != nil {
		return nil, errors.Annotate(err, "failed to marshal dynamic update").Err()
	}
	jsonStr := string(jsonBytes)

	// Find all placeholders and replaces them with the value
	// corresponding in the lookup table.
	// Placeholders should be a combination of letters, digits,
	// hyphens, and underscores.
	placeholders := regexp.MustCompile(PlaceholderRegex)
	jsonStr = placeholders.ReplaceAllStringFunc(jsonStr, func(placeholder string) string {
		trimmed := strings.TrimLeft(placeholder, "${")
		lookupKey := strings.TrimRight(trimmed, "}")
		if value, ok := lookup[lookupKey]; ok {
			return value
		}
		return placeholder
	})

	resolvedUpdate := &api.UserDefinedDynamicUpdate{}
	unmarshaller := protojson.UnmarshalOptions{
		DiscardUnknown: true,
		AllowPartial:   true,
	}
	err = unmarshaller.Unmarshal([]byte(jsonStr), resolvedUpdate)
	if err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal dynamic update").Err()
	}

	return resolvedUpdate, nil
}
