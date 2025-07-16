// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
)

func TestScheduleAutorepair(t *testing.T) {
	t.Parallel()

	ctx := auth.WithState(context.Background(), &authtest.FakeState{
		FakeDB: authtest.NewFakeDB(),
	})

	t.Run("fails if no unit names are provided", func(t *testing.T) {
		consoleFrontend := NewFleetConsoleFrontend().(*FleetConsoleFrontend)
		req := &fleetconsolerpc.ScheduleAutorepairRequest{UnitNames: []string{}}
		_, err := consoleFrontend.ScheduleAutorepair(ctx, req)
		assert.Loosely(t, err, should.NotBeNil)
		assert.Loosely(t, err.Error(), should.ContainSubstring("at least one unit name is required"))
	})

	t.Run("fails if buildbucket client is nil", func(t *testing.T) {
		consoleFrontend := NewFleetConsoleFrontend().(*FleetConsoleFrontend)
		originalClient := consoleFrontend.bbclient
		consoleFrontend.bbclient = nil
		defer func() { consoleFrontend.bbclient = originalClient }()

		req := &fleetconsolerpc.ScheduleAutorepairRequest{UnitNames: []string{"unit1"}}

		_, err := consoleFrontend.ScheduleAutorepair(ctx, req)
		assert.Loosely(t, err, should.NotBeNil)
		assert.Loosely(t, err.Error(), should.ContainSubstring("buildbucket client is nil"))
	})

}
