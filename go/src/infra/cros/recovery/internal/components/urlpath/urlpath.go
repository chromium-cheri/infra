// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package urlpath

import (
	"context"
	"fmt"
	"net/url"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/scopes"
)

// EnrichWithTrackingIds enrich URL with Swarming-task-ID and BB-task-ID.
//
// Expected result: http://Addr:8082/swarming/<swarming_task_id>/bbid/<bbid>/<original URL>
// Order and present of Ids is critical as server has hardcoded regexes to extra values.
func EnrichWithTrackingIds(ctx context.Context, urlpath string) (string, error) {
	if urlpath == "" {
		return urlpath, nil
	}
	parsedURL, err := url.Parse(urlpath)
	if err != nil {
		return "", errors.Annotate(err, "enrich with tracking ids").Err()
	}
	var swarmingTaskId string
	var bbId string
	if id, ok := scopes.GetParam(ctx, scopes.ParamKeySwarmingTaskID); ok {
		swarmingTaskId = fmt.Sprintf("%s", id)
	}
	if id, ok := scopes.GetParam(ctx, scopes.ParamKeyBuildbucketID); ok {
		bbId = fmt.Sprintf("%s", id)
	}
	if swarmingTaskId == "" {
		swarmingTaskId = "fake_swarming_task_id"
	}
	if bbId == "" {
		bbId = "fake_bb_task_id"
	}
	parsedURL.Path, err = url.JoinPath("swarming", swarmingTaskId, "bbid", bbId, parsedURL.Path)
	if err != nil {
		return "", errors.Annotate(err, "enrich with tracking ids").Err()
	}
	return parsedURL.String(), nil
}
