// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"testing"

	"golang.org/x/net/context"

	"infra/appengine/cr-audit-commits/buildstatus"
)

func TestBuildStatus(t *testing.T) {
	// TODO(robertocn): Mock the http response from milo so that this test
	// makes no actual http requests.
	bi, err := buildstatus.GetBuildInfo(context.Background(), "chromium", "Win", "58060")
	if err != nil {
		t.Error("Unexpected error when calling LogFrom", err.Error())
		return
	}
	t.Log(bi)
}
