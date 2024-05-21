// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main is the entrypoint to BotsRegulator.
package main

import (
	"context"
	"flag"
	"time"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/server"
	scron "go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/module"

	"infra/cros/botsregulator/internal/cache"
	"infra/cros/botsregulator/internal/cron"
	"infra/cros/botsregulator/internal/regulator"
)

// TTL is the time to live for BotsRegulator cache entries.
// This is used to avoid unnecessary cron runs.
const TTL = time.Hour

func main() {
	mods := []module.Module{
		scron.NewModuleFromFlags(),
		cfgmodule.NewModule(&cfgmodule.ModuleOptions{ServiceHost: "luci-config.appspot.com"}),
	}

	r := regulator.RegulatorOptions{}
	r.RegisterFlags(flag.CommandLine)

	server.Main(nil, mods, func(srv *server.Server) error {
		logging.Infof(srv.Context, "starting server")
		// simpleCache keeps track of the previous migration file.
		// The cache is stored in the server's context.
		simpleCache := cache.NewCache[string, [64]byte](TTL)
		srv.Context = cache.WithCache(srv.Context, simpleCache)

		scron.RegisterHandler("regulate-bots", func(ctx context.Context) error {
			ctx = logging.SetField(ctx, "activity", "regulate-bots")
			err := cron.Regulate(ctx, &r)
			if err != nil {
				// cron failed. Clear the cache to start fresh.
				if c := cache.FromContext[string, [64]byte](ctx); c != nil {
					c.Clear()
				}
			}
			return err
		})
		scron.RegisterHandler("migrate-bots", func(ctx context.Context) error {
			ctx = logging.SetField(ctx, "activity", "migrate-bots")
			err := cron.Migrate(ctx, &r)
			if err != nil {
				// cron failed. Clear the cache to start fresh.
				if c := cache.FromContext[string, [64]byte](ctx); c != nil {
					c.Clear()
				}
			}
			return err
		})
		return nil
	})
}
