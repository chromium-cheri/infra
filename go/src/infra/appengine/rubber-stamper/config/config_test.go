// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/gae/impl/memory"
)

var sampleValidCfg = `
	host_configs: {
		key: "test-host"
		value: {}
	}
`

func TestConfig(t *testing.T) {
	Convey("loads config and updates context", t, func() {
		ctx := memory.Use(context.Background())
		ctx = WithTestingContext(ctx, sampleValidCfg)

		cfg, err := Get(ctx)
		So(err, ShouldBeNil)
		_, ok := cfg.HostConfigs["test-host"]
		So(ok, ShouldEqual, true)
	})
}
