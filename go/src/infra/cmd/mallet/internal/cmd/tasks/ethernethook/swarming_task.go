// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ethernethook

import (
	"context"
	"strings"

	"cloud.google.com/go/storage"
	"go.chromium.org/luci/common/errors"
)

type SwarmingTaskQuery struct {
	Bucket string
	Prefix string
}

type SwarmingTaskQueryResult struct {
	StatusHTML     string
	RecoverDUTsLog string
}

func (tq *SwarmingTaskQuery) GetPaths(ctx context.Context, e *extendedGSClient) ([]*storage.ObjectAttrs, error) {
	objectAttrs, err := e.LsSmall(ctx, tq.Bucket, &storage.Query{
		Prefix: tq.Prefix,
	})
	return objectAttrs, errors.Annotate(err, "get paths").Err()
}

func (tq *SwarmingTaskQuery) GetResult(ctx context.Context, e *extendedGSClient) (*SwarmingTaskQueryResult, error) {
	res := SwarmingTaskQueryResult{}
	objectAttrs, err := tq.GetPaths(ctx, e)
	if err != nil {
		return nil, errors.Annotate(err, "get result").Err()
	}
	for _, objectAttr := range objectAttrs {
		name := e.ExpandName(tq.Bucket, objectAttr)
		switch {
		case name == "":
			continue
		case CheckStatusHTMLPath(name) == nil:
			if res.StatusHTML != "" {
				return nil, errors.Reason("duplicate entry %q and %q", res.StatusHTML, name).Err()
			}
			res.StatusHTML = name
		case CheckStatusRecoverDUTsLog(name) == nil:
			if res.RecoverDUTsLog != "" {
				return nil, errors.Reason("duplicate entry %q and %q", res.RecoverDUTsLog, name).Err()
			}
			res.RecoverDUTsLog = name
		}
	}
	return &res, nil
}

// CheckStatusHTMLPath assumes that its argument is a valid GS URL and returns nil if and only if it is
// a heuristically valid result_summary.html item.
func CheckStatusHTMLPath(gsURL string) error {
	const suffix = "/result_summary.html"
	if strings.HasSuffix(gsURL, suffix) {
		return nil
	}
	return errors.Reason("url %q does not end with %q", gsURL, suffix).Err()
}

func CheckStatusRecoverDUTsLog(gsURL string) error {
	const suffix = "/recovery_duts.log"
	if strings.HasSuffix(gsURL, suffix) {
		return nil
	}
	return errors.Reason("url %q does not end with %q", gsURL, suffix).Err()
}
