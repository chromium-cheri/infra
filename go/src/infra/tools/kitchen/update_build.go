// Copyright 2018 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"sync"

	"go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/logging"
)

// runBuildUpdater calls client.UpdateBuild.
// Assumes requests are not mutated.
// Assumes latest request overrides preceding ones.
// Exits when requests is closed.
// Logs transient errors and returns a fatal error, if any.
func runBuildUpdater(ctx context.Context, client buildbucketpb.BuildsClient, requests <-chan *buildbucketpb.UpdateBuildRequest) error {
	var latest *buildbucketpb.UpdateBuildRequest
	done := false
	ver := 0
	cond := sync.NewCond(&sync.Mutex{})

	// Listen to new requests.
	go func() {
		for {
			req, ok := <-requests
			cond.L.Lock()
			if ok {
				latest = req
			} else {
				done = true
			}
			ver++
			cond.L.Unlock()
			cond.Signal()

			if !ok {
				break
			}
		}
	}()

	// Send requests.
	seenVer := 0
	for {
		// Wait for news.
		cond.L.Lock()
		for seenVer == ver {
			cond.Wait()
		}
		req := latest
		exit := done
		seenVer = ver
		cond.L.Unlock()

		switch _, err := client.UpdateBuild(ctx, req); {
		case err != nil && exit:
			// RPC failed, but it is time to exit, so return the error.
			return err

		case err != nil:
			// Do not bail out yet.
			// We may succeed next time.
			logging.Errorf(ctx, "UpdateBuild RPC failed: %s", err)

		case exit:
			return nil
		}
	}
}
