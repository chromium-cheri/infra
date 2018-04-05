// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"fmt"
	"regexp"
)

// PatchSetNumber extracts the patch set number from a revision ref.
func PatchSetNumber(revision string) string {
	_, patch := extractCLPatchSetNumbers(revision)
	return patch
}

// CLNumber extracts the CL number from a revision ref.
func CLNumber(revision string) string {
	cl, _ := extractCLPatchSetNumbers(revision)
	return cl
}

// GerritURL makes a URL to link to a particular revision.
func GerritURL(host, revision string) string {
	cl, patch := extractCLPatchSetNumbers(revision)
	if cl == "" && patch == "" {
		return ""
	}
	return fmt.Sprintf("%s/c/%s/%s", host, cl, patch)
}

func extractCLPatchSetNumbers(revision string) (string, string) {
	re := regexp.MustCompile("^refs/changes/[0-9]+/([0-9]+)/([0-9]+)$")
	matches := re.FindStringSubmatch(revision)
	if matches == nil {
		return "", ""
	}
	return matches[1], matches[2]
}
