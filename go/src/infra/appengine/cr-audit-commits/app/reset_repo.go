// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crauditcommits

import (
	"net/http"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

func ResetRepo(rc *router.Context) {
	// One-time use.
	ctx, resp, _ := rc.Context, rc.Writer, rc.Request

	repoState := &RepoState{RepoURL: "https://chromium.googlesource.com/chromium/src.git/+/refs/branch-heads/3325"}
	if err := ds.Get(ctx, repoState); err != nil{
		logging.Errorf(ctx, "Could not retrieve RepoState")
		http.Error(resp, err.Error(), 500)
		return
	}

	cfgk := ds.KeyForObj(ctx, repoState)

	cq := ds.NewQuery("RelevantCommit").Ancestor(cfgk)

	keys := []*ds.Key{}

	if err := ds.GetAll(ctx, cq, &keys); err != nil {
		logging.Errorf(ctx ,"Error retrieving relevant commit keys")
		http.Error(resp, err.Error(), 500)
		return
	}
	ds.Delete(ctx, keys)

	newkeys := []*ds.Key{}

	if err := ds.GetAll(ctx, cq, &newkeys); err != nil {
		logging.Errorf(ctx ,"Error retrieving keys after deletion")
		http.Error(resp, err.Error(), 500)
		return
	}

	if len(newkeys) != 0 {
		logging.Errorf(ctx ,"Some keys were not removed")
		http.Error(resp, "Some keys were not removed", 500)
		return
	}

}

