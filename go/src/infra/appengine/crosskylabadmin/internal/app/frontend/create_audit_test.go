// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"testing"

	"infra/appengine/crosskylabadmin/internal/app/frontend/routing"
)

func TestRouteAuditTaskImpl(t *testing.T) {
	if taskType, _ := routeAuditTaskImpl(context.Background(), nil); taskType != routing.Legacy {
		t.Errorf("route audit task should always return legacy")
	}
}
