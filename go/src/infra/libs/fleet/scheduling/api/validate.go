// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"errors"
	"fmt"
)

// Validate validates inputs of ScheduleTaskRequest.
func (r *ScheduleTaskRequest) Validate() error {
	if r.GetConfig() == nil {
		return errors.New("invalid argument: no config found")
	}
	if r.GetConfig().GetSchedukeBackend() == nil {
		return fmt.Errorf("invalid argument: bad backend: want scheduke backend, got %v", r.GetConfig())
	}
	if r.GetBuildbucketRequest() == nil {
		return fmt.Errorf("invalid argument: no BB request")
	}
	if r.GetDeviceName() == "" {
		return fmt.Errorf("invalid format: no device name")
	}
	return nil
}

// Validate validates inputs of CancelTasksRequest.
func (r *CancelTasksRequest) Validate() error {
	if r.GetTaskIds() == nil {
		return fmt.Errorf("invalid argument: no task IDs")
	}
	return nil
}

// Validate validates inputs of ShouldUseDMRequest.
func (r *ShouldUseDMRequest) Validate() error {
	if r.GetConfig().GetSchedukeBackend().GetPool() == "" {
		return fmt.Errorf("invalid argument: no pool")
	}
	return nil
}
