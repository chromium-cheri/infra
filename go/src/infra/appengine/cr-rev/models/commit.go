// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package models

// Commit is a document in datastore
type Commit struct {
	ID             string `gae:"$id"`
	Host           string `gae:",noindex"`
	Repository     string `gae:",noindex"`
	Sha1           string
	PositionRef    string `gae:",noindex"`
	PositionNumber int    `gae:",noindex"`
	CommitMessage  string `gae:",noindex"`
}
