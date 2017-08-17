// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"

	"go.chromium.org/luci/server/router"
)

// commitAuditor applies the appropriate rules to a given commit and raises an
// alert if at least one of them fails.
//
// It expects the params:
//	- 'commit': a Commit struct, json-serialized to a string.
//
// The result of executing these rules will be saved to the corresponding
// RelevantCommit entity in the datastore.
func commitAuditor(rc *router.Context) {
	resp := rc.Writer
	// TODO(robertocn): Implement this handler.
	http.Error(resp, "Commit Auditor Handler not implemented yet", 501)
	return
}
