// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package convert

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	kartepb "infra/cros/karte/api"
	"infra/cros/karte/internal/types"
)

func TestConvertActionEntity(t *testing.T) {
	t.Parallel()
	entity := &types.ActionEntity{
		ID: "FAKE-ENTITY-ID",
	}
	expectedAction := &kartepb.Action{
		Name: "FAKE-ENTITY-ID",
	}
	action, err := Action(entity)
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if action == nil {
		t.Errorf("action unexpectedly nil")
	}
	if diff := cmp.Diff(expectedAction, action, protocmp.Transform()); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}

func TestConvertActionEntities(t *testing.T) {
	t.Parallel()
	entities := []*types.ActionEntity{
		{
			ID: "FAKE-ENTITY-ID",
		},
	}
	expectedActions := []*kartepb.Action{
		{
			Name: "FAKE-ENTITY-ID",
		},
	}
	actions, err := Actions(entities)
	// panic(fmt.Sprintf("%v", actions))
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if actions == nil {
		t.Errorf("actions unexpectedly nil")
	}
	if len(actions) == 0 {
		t.Errorf("actions unexpectedly empty")
	}
	if actions[0] == nil {
		t.Errorf("bad")
	}
	if diff := cmp.Diff(expectedActions, actions, protocmp.Transform()); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}
