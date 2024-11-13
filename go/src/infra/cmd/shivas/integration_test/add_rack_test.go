// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package integration_test

import (
	"context"
	"fmt"
	"infra/cmd/shivas/shivasclilib"
	"testing"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/auth/authtest"
	"go.chromium.org/luci/server/servertest"
)

// TestAddRack tests adding a rack to UFS.
func TestAddRack(t *testing.T) {
	// t.Parallel()

	ctx := context.Background()
	testServer, err := servertest.RunServer(ctx, &servertest.Settings{
		Options: &server.Options{
			AuthDBProvider: (&authtest.FakeDB{}).AsProvider(),
		},
	})

	assert.That(t, err, should.ErrLike(nil))
	assert.Loosely(t, testServer, should.NotBeNil)

	clitool := shivasclilib.GetApplication()

	args := []string{"add", "rack", "-name=test-rack", "-zone=cros_googler_desk", "-namespace=os", fmt.Sprintf("--ufs-address=%s", testServer.HTTPAddr())}
	exitStatus := subcommands.Run(clitool, args)

	assert.That(t, exitStatus, should.Equal(0))
}
