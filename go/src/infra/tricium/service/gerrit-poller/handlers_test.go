// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"reflect"
	"testing"
	"time"

	"golang.org/x/build/gerrit"
)

func TestFilterOutSeenChanges(t *testing.T) {
	changes := []gerrit.ChangeInfo{
		{
			CurrentRevision: "qrstuvxy",
		},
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
			"Filter no revision of previous poll",
			changes,
			&GerritPoll{
				LastRevisions: []string{"blablabla"},
			},
			changes,
		},
		{
			"Filter one revision of previous poll",
			changes,
			&GerritPoll{
				LastRevisions: []string{
					changes[2].CurrentRevision,
				},
			},
			changes[:2],
		},
		{
			"Filter two revisions of previous poll",
			changes,
			&GerritPoll{
				LastRevisions: []string{
					changes[1].CurrentRevision,
					changes[2].CurrentRevision,
				},
			},
			changes[:1],
		},
		{
			"Filter all revisions of previous poll",
			changes,
			&GerritPoll{
				LastRevisions: []string{
					changes[0].CurrentRevision,
					changes[1].CurrentRevision,
					changes[2].CurrentRevision,
				},
			},
			[]gerrit.ChangeInfo{},
		},
		{
			"No previous poll, no filtering",
			changes,
			&GerritPoll{
				LastRevisions: []string{},
			},
			changes,
		},
	}
	for _, test := range tests {
		got := filterOutSeenChanges(test.changes, test.poll)
		if !reflect.DeepEqual(got, test.expected) {
			t.Fatalf("For %s with poll: %+v; expected: %+v, got: %+v", test.desc, test.poll, test.expected, got)
		}
	}
}

func TestExtractLastChanges(t *testing.T) {
	const form = "2006-01-02 15:04:05.000000000"
	ts := make([]time.Time, 3)
	var err1, err2, err3 error
	ts[0], err1 = time.Parse(form, "2016-10-01 10:00:05.640000000")
	ts[1], err2 = time.Parse(form, "2016-10-01 10:00:05.240000000")
	ts[2], err3 = time.Parse(form, "2016-10-01 10:00:04.120000000")
	if err1 != nil || err2 != nil || err3 != nil {
		t.Fatalf("Failed to setup test: %v, %v, %v", err1, err2, err3)
	}
	r := []string{
		"qrstuvxy",
		"ijklmnop",
		"abcdefgh",
	}
	changes := []gerrit.ChangeInfo{
		{
			Updated:         gerrit.TimeStamp(ts[0]),
			CurrentRevision: r[0],
		},
		{
			Updated:         gerrit.TimeStamp(ts[1]),
			CurrentRevision: r[1],
		},
		{
			Updated:         gerrit.TimeStamp(ts[2]),
			CurrentRevision: r[2],
		},
	}
	tests := []struct {
		desc     string
		changes  []gerrit.ChangeInfo
		expected []string
	}{
		{
			"Extract last changes",
			changes,
			r[:2],
		},
	}
	for _, test := range tests {
		got := extractLastChanges(test.changes)
		if !reflect.DeepEqual(got, test.expected) {
			t.Fatalf("For %s; expected: %+v (len:%d), got: %+v (len:%d)",
				test.desc, test.expected, len(test.expected), got, len(got))
		}
	}
}
