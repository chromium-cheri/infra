// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tests

import (
	"context"
	"testing"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/server/servertest"

	"infra/cmd/shivas/clilib"
	"infra/unifiedfleet/cmd/ufs-service/serverlib"
)

// TestGetDUT tests adding a DUT to UFS.
func TestGetDUT(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	testUFSServer, err := servertest.RunServer(ctx, &servertest.Settings{
		Modules: serverlib.Modules(),
		Init:    serverlib.ServerMainFactory(serverlib.ConfigLoader(nil)),
	})

	assert.That(t, err, should.ErrLike(nil))
	assert.Loosely(t, testUFSServer, should.NotBeNil)

	shivasApp := clilib.Application()

	exitStatus := subcommands.Run(shivasApp, []string{"get", "dut"})
	assert.That(t, exitStatus, should.Equal(0))
}
