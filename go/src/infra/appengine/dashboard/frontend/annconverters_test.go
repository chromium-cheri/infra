// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"
	"infra/appengine/dashboard/backend"
	"reflect"
	"testing"
	"time"

	"github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/gae/service/datastore"
	"golang.org/x/net/context"
)

func TestIngestPlatforms(t *testing.T) {
	testCases := []struct {
		platforms []*dashpb.Platform
		expected  []*backend.Platform
	}{
		{
			platforms: []*dashpb.Platform{},
			expected:  []*backend.Platform{},
		},
		{
			platforms: []*dashpb.Platform{
				{
					Name:     "monorail",
					UrlPaths: []string{"p/chromium/*", "p/monorail/*"},
				},
				{Name: "som"},
			},
			expected: []*backend.Platform{
				{
					Name:     "monorail",
					URLPaths: []string{"p/chromium/*", "p/monorail/*"},
				},
				{Name: "som"},
			},
		},
	}
	for i, tc := range testCases {
		actual := IngestPlatforms(tc.platforms)
		if !reflect.DeepEqual(actual, tc.expected) {
			t.Errorf("%d: expected %+v, found %+v", i, tc.expected, actual)
		}
	}
}

func TestConvertAnnouncement(t *testing.T) {
	ctx := context.Background()
	startTS := int64(764797594)
	endTS := int64(764883994)
	testCases := []struct {
		bundled  backend.BundledAnnouncement
		expected *dashpb.Announcement
	}{
		{
			bundled: backend.BundledAnnouncement{
				Announcement: &backend.Announcement{
					ID:        1234,
					Retired:   true,
					Message:   "CQ issues",
					Creator:   "trooper",
					StartTime: time.Unix(startTS, 0),
					EndTime:   time.Unix(endTS, 0),
				},
				Platforms: []*backend.Platform{
					{Name: "monorail"},
					{
						Name:            "gerrit",
						URLPaths:        []string{"c/infra/infra/*", "src/*"},
						AnnouncementKey: &datastore.Key{},
						ID:              123456,
					},
				},
			},
			expected: &dashpb.Announcement{
				Id:             1234,
				MessageContent: "CQ issues",
				Creator:        "trooper",
				Retired:        true,
				StartTime:      &timestamp.Timestamp{Seconds: startTS},
				EndTime:        &timestamp.Timestamp{Seconds: endTS},
				Platforms: []*dashpb.Platform{
					{Name: "monorail"},
					{
						Name:     "gerrit",
						UrlPaths: []string{"c/infra/infra/*", "src/*"},
					},
				},
			},
		},
		{
			bundled: backend.BundledAnnouncement{
				Announcement: &backend.Announcement{
					ID:        13,
					StartTime: time.Unix(startTS, 0),
					EndTime:   time.Unix(endTS, 0),
				},
			},
			expected: &dashpb.Announcement{
				Id:             13,
				MessageContent: "",
				Creator:        "",
				Retired:        false,
				StartTime:      &timestamp.Timestamp{Seconds: startTS},
				EndTime:        &timestamp.Timestamp{Seconds: endTS},
				Platforms:      []*dashpb.Platform{},
			},
		},
	}
	for i, tc := range testCases {
		actual, err := ConvertAnnouncement(ctx, tc.bundled)
		if err != nil {
			t.Errorf("%d: unexpected error - %s", i, err)
		}
		if !reflect.DeepEqual(tc.expected, actual) {
			t.Errorf("%d: expected %+v, found %+v", i, tc.expected, actual)
		}
	}
}
