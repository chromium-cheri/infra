// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scheduling

import (
	"context"
	"testing"

	"go.chromium.org/luci/auth"

	"infra/libs/fleet/scheduling/api"
)

func TestNewTaskSchedulingApi_unimplemented(t *testing.T) {
	ctx := context.Background()
	ts, err := NewTaskSchedulingAPI(ctx, api.ProviderId_PROVIDER_ID_UNSPECIFIED, api.Environment_ENV_PRODUCTION, auth.Options{})
	if ts != nil {
		t.Errorf("TaskSchedulingAPI = %v, but want nil", ts)
	}
	if err == nil {
		t.Errorf("error should not be nil")
	}
}
