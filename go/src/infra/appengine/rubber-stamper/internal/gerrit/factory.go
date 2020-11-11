// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerrit

import (
	"context"
	"time"

	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/common/data/caching/lru"

	"infra/appengine/rubber-stamper/internal/auth"
)

type factory struct {
	clientCache *lru.Cache // caches Gerrit Clients
}

func newFactory() *factory {
	return &factory{
		// rubber-stamper supports <20 gerrit hosts.
		clientCache: lru.New(20),
	}
}

func (f *factory) makeClient(ctx context.Context, gerritHost string) (Client, error) {
	client, err := f.clientCache.GetOrCreate(ctx, gerritHost, func() (value interface{}, ttl time.Duration, err error) {
		if value, err = gerrit.NewRESTClient(auth.GetHTTPClient(ctx), gerritHost, true); err == nil {
			ttl = 10 * time.Minute
		}
		return
	})
	return client, err
}
