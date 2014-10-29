// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"sort"
	"strings"

	"infra/logdog/core/butler/stream"
)

type TagVar struct {
	Tags stream.TagMap
}

// Implements Value.String
func (v *TagVar) String() string {
	if v == nil || v.Tags == nil {
		return ""
	}

	keys := make([]string, 0, len(v.Tags))
	for k := range v.Tags {
		keys = append(keys, k)
	}
	sort.Sort(sort.StringSlice(keys))

	for idx, k := range keys {
		value := v.Tags[k]
		if value != "" {
			keys[idx] = fmt.Sprintf("%s=%s", k, value)
		}
	}
	return strings.Join(keys, ",")
}

// Implements Value.Set
func (v *TagVar) Set(key string) error {
	key = strings.TrimSpace(key)
	if len(key) == 0 {
		return fmt.Errorf("Cannot specify an empty tag.")
	}

	var value string
	idx := strings.Index(key, "=")
	switch {
	case idx == -1:
		break

	case idx == 0:
		return fmt.Errorf("Cannot have tag with empty key.")

	case idx > 0:
		key, value = key[:idx], key[idx+1:]
	}

	if v.Tags == nil {
		v.Tags = make(stream.TagMap)
	}
	if _, ok := v.Tags[key]; ok {
		return fmt.Errorf("The tag '%s' has already been defined.", key)
	}
	v.Tags[key] = value
	return nil
}
