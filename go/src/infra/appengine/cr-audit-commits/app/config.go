// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

// Add queue names for new repos here. Don't forget to update queue.yaml too.
var QueueNames = map[string]string{
	"https://chromium.googlesource.com/chrmium/src.git/+/master": "chromium_src_queue",
}

// For each monitored repository, map email accounts to rules.
var RuleMap = map[string]map[string][]RuleFunc{
	"https://chromium.googlesource.com/chrmium/src.git/+/master": {
		"findit-for-me@appspot.gserviceaccount.com": {
			DummyRule,
		},
	},
}
