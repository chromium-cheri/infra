// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

func TestConfig(t *testing.T) {
	Convey("SetTestConfig updates context config", t, func() {
		sampleCfg := createConfig()

		c := memory.Use(context.Background())
		SetTestConfig(c, sampleCfg)

		cfg, err := Get(c)
		So(err, ShouldBeNil)
		So(cfg, ShouldResembleProto, sampleCfg)
	})
}
