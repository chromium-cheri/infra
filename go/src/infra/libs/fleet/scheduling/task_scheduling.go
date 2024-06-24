// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scheduling

import (
	"context"
	"fmt"

	"go.chromium.org/luci/auth"

	"infra/libs/fleet/scheduling/api"
	"infra/libs/fleet/scheduling/internal/scheduke"
)

const (
	// Scheduke backend provider ID.
	SchedukeProviderID = api.ProviderId_PROVIDER_ID_SCHEDUKE
)

// NewTaskSchedulingAPI serves as the entry point to the task scheduling
// library by returning an api.TaskSchedulingAPI for the given provider.
func NewTaskSchedulingAPI(ctx context.Context, pid api.ProviderId, env api.Environment, authOpts auth.Options) (api.TaskSchedulingAPI, error) {
	switch pid {
	case SchedukeProviderID:
		return scheduke.New(ctx, env, authOpts)
	default:
		return nil, fmt.Errorf("provider %v is not implemented", pid)
	}
}
