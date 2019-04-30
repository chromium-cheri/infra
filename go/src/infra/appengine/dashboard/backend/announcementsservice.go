// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backend

import "time"

type Announcement struct {
	ID        string `gae:"$id"`
	Retired   bool
	StartTime time.Time
	EndTime   time.Time
	Message   String
	Creator   String
}

type Platform struct {
	ID              string `gae:"$id"`
	AnnouncementKey `gae:"$parent"`
	Name            String
	URLPaths        []String
}
