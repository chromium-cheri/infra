// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"reflect"
	"testing"

	"golang.org/x/build/gerrit"
)

func TestFilterOutSeenChanges(t *testing.T) {
	changes := []gerrit.ChangeInfo{
		{
			CurrentRevision: "ijklmnop",
		},
		{
			CurrentRevision: "abcdefgh",
		},
	}
	tests := []struct {
		desc     string
		changes  []gerrit.ChangeInfo
		poll     *GerritPoll
		expected []gerrit.ChangeInfo
	}{
		{
			"Filter revision of previous poll",
			changes,
			&GerritPoll{
				LastRevision: "abcdefgh",
			},
			[]gerrit.ChangeInfo{
				{
					CurrentRevision: "ijklmnop",
				},
			},
		},
		{
			"No previous poll, no filtering",
			changes,
			&GerritPoll{
				LastRevision: "",
			},
			changes,
		},
	}

	for _, test := range tests {
		got := filterOutSeenChanges(test.changes, test.poll)
		if !reflect.DeepEqual(got, test.expected) {
			t.Fatalf("For %s; expected: %#v, got: %#v", test.desc, test.expected, got)
		}
	}
}
