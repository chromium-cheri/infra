// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import (
	"time"

	"go.chromium.org/gae/service/datastore"
)

// Announcement contains details of an announcement
type Announcement struct {
	ID        int64 `gae:"$id"`
	Retired   bool
	StartTime time.Time
	EndTime   time.Time
	Message   string
	Creator   string
}

// Platform contains information for where and how an ancestor Announcement should be displayed.
type Platform struct {
	ID              int64          `gae:"$id"`
	AnnouncementKey *datastore.Key `gae:"$parent"`
	Name            string
	URLPaths        []string
}

// BundledAnnouncement holds an Announcement and []Platforms that should belong to the Announcement.
type BundledAnnouncement struct {
	Announcement *Announcement
	Platforms    []*Platform
}

// TODO(jojwang): This file will hold methods that save Announcements and Platforms to datastore.
