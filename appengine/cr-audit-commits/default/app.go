// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"
)

func init() {
	http.HandleFunc("/commit_scanner", commitScanner)
	http.HandleFunc("/commit_auditor", commitAuditor)
}
