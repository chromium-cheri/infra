// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"
	"testing"

	"github.com/golang/protobuf/proto"
	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/cfgclient"
	cfgmem "go.chromium.org/luci/config/impl/memory"
	"go.chromium.org/luci/config/server/cfgcache"
	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/caching"
)

var sampleValidCfg = `
	host_configs: {
		key: "test-host"
		value: {}
	}
`

func TestConfig(t *testing.T) {
	Convey("loads config and updates context", t, func() {
		var sampleCfg Config
		proto.UnmarshalText(sampleValidCfg, &sampleCfg)

		ctx := memory.Use(context.Background())
		ctx = Setup(ctx)

		cachedCfg, _ := ctx.Value(&clientCtxKey).(*cfgcache.Entry)
		ctx = caching.WithEmptyProcessCache(ctx)
		ctx = cfgclient.Use(ctx, cfgmem.New(map[config.Set]cfgmem.Files{
			"services/${appid}": {
				cachedCfg.Path: sampleCfg.String(),
			},
		}))

		cfg, err := Get(ctx)
		So(err, ShouldBeNil)
		_, ok := cfg.HostConfigs["test-host"]
		So(ok, ShouldEqual, true)
	})
}
