// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commitlog

// Commit represents the data for a commit as retrieved from gitiles
// (approximately).
type Commit struct{
	CommitHash string
	Tree string
	Parents []string
	AuthorName string
	AuthorEmail string
	AuthorTime string
	CommitterName string
	CommitterEmail string
	CommitterTime string
	CommitMessage string
	Repo string
}

