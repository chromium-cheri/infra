// Copyright 2023 The Chromium OS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scopes

import (
	"context"
)

const (
	ParamKeyStableVersionServicePath = "stable_version_service_path"
	ParamKeyInventoryServicePath     = "inventory_service_path"
)

// Special type to describe mapping of params of context
type ParamsValueType = map[string]any

// WithParams sets params value map to the context.
// Each set merge map with previous existing set.
func WithParams(ctx context.Context, params ParamsValueType, merge bool) context.Context {
	if params == nil {
		panic("Cannot set nil as map")
	}
	var newMap ParamsValueType
	if merge {
		newMap = getParams(ctx)
		if newMap == nil {
			newMap = make(ParamsValueType)
		}
		for k, v := range params {
			newMap[k] = v
		}
	} else {
		newMap = params
	}
	return context.WithValue(ctx, ctxParamsKey, newMap)
}

// GetParam returns value and bool if key is present in the params.
func GetParam(ctx context.Context, key string) (val any, ok bool) {
	params := getParams(ctx)
	if params == nil {
		return nil, false
	}
	param, ok := params[key]
	return param, ok
}

func getParams(ctx context.Context) ParamsValueType {
	if params, ok := ctx.Value(ctxParamsKey).(ParamsValueType); ok {
		return params
	}
	return nil
}
