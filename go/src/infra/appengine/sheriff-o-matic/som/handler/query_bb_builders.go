// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handler

import (
	"infra/appengine/sheriff-o-matic/som/client"
	"net/http"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"
)

// GetListBuckets return the list of buckets
func GetListBuckets(c context.Context) {

}

// QueryBBBuildersHandler queries buildbucket for existing builders
// and updates datastore.
func QueryBBBuildersHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	project := "chromium"
	bucket := "ci"
	builders, err := client.ListBuildersByBucket(c, project, bucket)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	logging.Infof(c, "Got builders: %v", builders)
	w.Write([]byte("ok"))
}
