// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
)

// TestFixture refers to a text fixture for unittest.
type TestFixture struct {
	T *testing.T
	C context.Context

	Configuration *ConfigurationServerImpl
}

func newTestFixtureWithContext(ctx context.Context, t *testing.T) (TestFixture, func()) {
	tf := TestFixture{T: t, C: ctx}
	mc := gomock.NewController(t)

	tf.Configuration = &ConfigurationServerImpl{}

	validate := func() {
		mc.Finish()
	}
	return tf, validate
}

func testingContext() context.Context {
	c := gaetesting.TestingContextWithAppID("dev~infra-unified-fleet-system")
	c = gologger.StdConfig.Use(c)
	c = logging.SetLevel(c, logging.Debug)
	datastore.GetTestable(c).Consistent(true)
	return c
}
