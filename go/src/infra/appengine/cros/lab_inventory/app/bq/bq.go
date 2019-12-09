// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bq

import (
	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
	"google.golang.org/appengine"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
)

// unique type to prevent assignment.
type bqClientKey struct{}

// unique key used to store and retrieve context.
var contextKey = bqClientKey{}

// Middleware loads the bq uploader setup and installs it into the context.
func Middleware(c *router.Context, next router.Handler) {
	projectID := appengine.AppID(c.Context)
	client, err := bigquery.NewClient(c.Context, projectID)
	if err != nil {
		logging.Warningf(c.Context, "failed to create new client: %v", err)
		return
	}
	c.Context = Use(c.Context, client)
	next(c)
}

// Get returns the config in c, or panics.
// See also Use and Middleware.
func Get(c context.Context) *bigquery.Client {
	return c.Value(contextKey).(*bigquery.Client)
}

// Use installs bigquery client into c.
func Use(c context.Context, bqClient *bigquery.Client) context.Context {
	return context.WithValue(c, contextKey, bqClient)
}
