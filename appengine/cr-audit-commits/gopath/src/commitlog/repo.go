// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package commitlog

import (
	"regexp"
)

// TODO(robertocn): Do we need any additional validation for repo strings?
var validRepoRE = "^https?://.*$"

// ValidRepo determines if a repository url is valid.
//
// Returns a bool.
func ValidRepo(r string) bool{
	match, _ := regexp.MatchString(validRepoRE, r)
	return match
}
