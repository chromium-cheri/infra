// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	"github.com/golang/protobuf/proto"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestRemoveInAction(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		action    *Action
		typ       string
		newAction *Action
		ok        bool
	}{
		{
			"empty action",
			nil,
			"recovery",
			nil,
			true,
		},
		{
			"action with one recovery",
			&Action{
				RecoveryActions: []string{"hi"},
			},
			"recovery",
			&Action{},
			true,
		},
		{
			"invalid type",
			nil,
			"894be813-6304-459a-8a60-f29e850fabfe",
			nil,
			false,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.newAction
			actual := proto.Clone(tt.action).(*Action)
			e := actual.Remove(tt.typ)
			if diff := cmp.Diff(expected, actual, protocmp.Transform()); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
			switch {
			case tt.ok && e != nil:
				t.Errorf("unexpected error: %s", e)
			case !tt.ok && e == nil:
				t.Errorf("error in unexpectedly nil")
			}
		})
	}
}
