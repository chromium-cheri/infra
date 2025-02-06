// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"context"
	"log"

	"infra/cros/cmd/ctpv2-filters/test-finder/common"
	"infra/cros/cmd/ctpv2-filters/test-finder/finders"

	"go.chromium.org/chromiumos/config/go/test/api"
)

func FindTests(ctx context.Context, req *api.InternalTestplan, log *log.Logger) (*api.InternalTestplan, error) {
	finders := getFindersFromRequest(ctx, req, log)
	allResults := []*api.InternalTestplan{}
	for _, finder := range finders {
		rspn, _ := finder.FindTestsAB()
		if rspn != nil {
			allResults = append(allResults, rspn)
		}
	}
	return flattenResults(allResults), nil
}

func getFindersFromRequest(ctx context.Context, req *api.InternalTestplan, log *log.Logger) []common.FinderInterface {
	g3MoblyFinder := finders.NewG3MoblyFinder(ctx, req, log)
	finders := []common.FinderInterface{g3MoblyFinder}
	return finders
}

func flattenResults(allResults []*api.InternalTestplan) *api.InternalTestplan {
	return nil
}
