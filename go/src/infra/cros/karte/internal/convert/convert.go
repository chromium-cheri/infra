// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package convert

import (
	"fmt"
	"reflect"

	kartepb "infra/cros/karte/api"
	"infra/cros/karte/internal/types"
)

// Action converts an ActionEntity or other value into an Action proto.
func Action(src interface{}) (*kartepb.Action, error) {
	switch src.(type) {
	case *types.ActionEntity:
		src := src.(*types.ActionEntity)
		if src == nil {
			return nil, fmt.Errorf("cannot convert nil *ActionEntity to *Action")
		}
		return &kartepb.Action{
			Name: src.ID,
		}, nil
	case types.ActionEntity:
		src := src.(types.ActionEntity)
		return Action(&src)
	}
	return nil, fmt.Errorf("bad type for Action: %s", reflect.TypeOf(src))
}

// Actions converts a sequence of values into a sequence of pointers to Action protos.
func Actions(src interface{}) ([]*kartepb.Action, error) {
	switch src.(type) {
	case []*types.ActionEntity:
		src := src.([]*types.ActionEntity)
		var dest []*kartepb.Action
		for _, item := range src {
			newItem, err := Action(item)
			if err != nil {
				return nil, err
			}
			dest = append(dest, newItem)
		}
		return dest, nil
	}
	return nil, fmt.Errorf("bad type for Actions: %s", reflect.TypeOf(src))
}
