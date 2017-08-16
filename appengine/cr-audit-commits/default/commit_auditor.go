// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"net/http"
)

// Add queue names for new repos here. Don't forget to update queue.yaml too.
var QueueNames = map[string]string{
	"https://chromium.googlesource.com/infra/infra/+/master": "infra_queue",
}

// commitAuditor applies the appropriate rules to a given commit and raises an
// alert if at least one of them fails.
//
// It expects the params:
//	- 'commit': a Commit struct, json-serialized to a string.
//	- and 'rules': a comma-separated list of rule names to run.
//
// The result of executing these rules will be saved to the corresponding
// RelevantCommit entity in the datastore.
func commitAuditor(w http.ResponseWriter, req *http.Request) {
	// TODO(robertocn): Implement this handler.
	http.Error(w, "Commit Auditor Handler not implemented yet", 501)
	return
}
