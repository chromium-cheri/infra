// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"
)

func init() {
	// Implemented in commit_scanner.go, point of entry for cron job.
	http.HandleFunc("/commit_scanner", commitScanner)

	// Implemented in commit_auditor.go, executes rules and raises alerts.
	http.HandleFunc("/commit_auditor", commitAuditor)
}
