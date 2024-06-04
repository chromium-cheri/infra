// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// resolveCommit resolves the given revision to a hash.
func resolveCommit(revision string) (string, error) {
	cmd := exec.Command("git", "rev-parse", revision)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("Failed to resolve revision '%s'.", revision)
	}
	return strings.TrimSpace(string(out)), nil
}

// getCommits returns a list of commits to benchmark at.
func getCommits(startRev string, numCommits int) ([]string, error) {
	// If we only want to benchmark at the current revision, return early.
	if numCommits == 1 {
		return []string{startRev}, nil
	}

	// Get the list of commits.
	cmd := exec.Command(
		"git",
		"log",
		"--max-count="+strconv.Itoa(numCommits*10),
		"--format=%h %ae",
		"--reverse",
		startRev)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Failed to get list of commits.")
	}

	// Split and filter the list of commits.
	commits := make([]string, 0, numCommits)
	for _, commit := range strings.Split(string(out), "\n") {
		parts := strings.Split(strings.TrimSpace(commit), " ")
		if len(parts) != 2 {
			return nil, fmt.Errorf("Failed to parse commit: %s", commit)
		}
		commits = append(commits, parts[0])

		if len(commits) >= numCommits {
			break
		}
	}

	return commits, nil
}
