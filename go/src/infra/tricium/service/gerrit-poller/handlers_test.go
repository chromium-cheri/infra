// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"golang.org/x/build/gerrit"
)

func TestFilterOutSeenChanges(t *testing.T) {
	changes := []gerrit.ChangeInfo{
		{
			ChangeID: "qrstuvxy",
		},
		{
			ChangeID: "ijklmnop",
		},
		{
			ChangeID: "abcdefgh",
		},
	}
	tests := []struct {
		desc     string
		changes  []gerrit.ChangeInfo
		poll     *GerritProject
		expected []gerrit.ChangeInfo
	}{
		{
			"filter no revision of previous poll",
			changes,
			&GerritProject{
				LastChangeID: "blablabla",
			},
			changes,
		},
		{
			"filter one revision of previous poll",
			changes,
			&GerritProject{
				LastChangeID: changes[2].ChangeID,
			},
			changes[:2],
		},
		{
			"filter two revisions of previous poll",
			changes,
			&GerritProject{
				LastChangeID: changes[1].ChangeID,
			},
			changes[:1],
		},
		{
			"filter all revisions of previous poll",
			changes,
			&GerritProject{
				LastChangeID: changes[0].ChangeID,
			},
			[]gerrit.ChangeInfo{},
		},
		{
			"no previous poll, no filtering",
			changes,
			&GerritProject{
				LastChangeID: "",
			},
			changes,
		},
	}
	for _, test := range tests {
		got := filterOutSeenChanges(test.changes, test.poll)
		if !reflect.DeepEqual(got, test.expected) {
			t.Fatalf("For [%s] with poll: %+v; expected: %+v, got: %+v",
				test.desc, test.poll, test.expected, got)
		}
	}
}

func TestComposeChangesQueryURL(t *testing.T) {
	const instance = "https://chromium.googlesource.com"
	const project = "playground/gerrit-tricium"
	const form = "2006-01-02 15:04:05.000000000"
	time, err := time.Parse(form, "2016-10-01 10:00:05.640000000")
	if err != nil {
		t.Fatalf("Failed to setup test: %v", err)
	}
	tests := []struct {
		desc     string
		poll     *GerritProject
		s        int
		expected string
	}{
		{
			"first page of poll",
			&GerritProject{
				Instance: instance,
				Project:  project,
				LastPoll: time,
			},
			0,
			fmt.Sprintf("%s/changes/?project:%s+after:%s&o=CURRENT_REVISION&s=0",
				instance, project, "2016-10-01%2010:00:05.640"),
		},
	}
	for _, test := range tests {
		got := composeChangesQueryURL(test.poll, test.s)
		if got == test.expected {
			t.Fatalf("For [%s]; expected: %s, got: %s", test.desc, test.expected, got)
		}
	}
}
