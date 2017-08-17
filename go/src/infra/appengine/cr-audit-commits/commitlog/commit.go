// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commitlog

// GitUser used for Commit.Author and Commit.Committer.
type GitUser struct {
	Name  string `json: "name"`
	Email string `json: "email"`
	Time  string `json: "time"`
}

// Commit represents the data for a commit as retrieved from gitiles
// (approximately).
type Commit struct {
	CommitHash    string   `json: "commit"`
	Tree          string   `json: "tree"`
	Parents       []string `json: "parents"`
	Author        GitUser  `json: author`
	Committer     GitUser  `json: "committer"`
	CommitMessage string   `json: "message"`
	Repo          string   `json: "-"`
}
