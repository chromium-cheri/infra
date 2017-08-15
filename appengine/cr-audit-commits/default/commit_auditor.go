// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"
)

func commitAuditor(w http.ResponseWriter, req *http.Request) {
	http.Error(w, "Commit Auditor Handler not implemented yet", 501)
	return
}
