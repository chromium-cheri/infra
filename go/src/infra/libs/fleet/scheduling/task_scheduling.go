// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scheduling

import (
	"fmt"

	"infra/libs/fleet/scheduling/api"
	"infra/libs/fleet/scheduling/internal/scheduke"
)

// NewTaskSchedulingApi serves as the entry point to the task scheduling
// library by returning an api.TaskSchedulingApi for the given provider.
func NewTaskSchedulingApi(pid api.ProviderId) (api.TaskSchedulingApi, error) {
	switch pid {
	case api.ProviderId_SCHEDUKE:
		return scheduke.New()
	default:
		return nil, fmt.Errorf("provider %v is not implemented", pid)
	}
}
