// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"

	protov1 "github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/cfgclient"
	cfgmem "go.chromium.org/luci/config/impl/memory"
	"go.chromium.org/luci/config/server/cfgcache"
	"go.chromium.org/luci/config/validation"
	"go.chromium.org/luci/server/caching"
	"google.golang.org/protobuf/proto"
)

var clientCtxKey = "infra/appengine/rubber-stamper/config.client"

// Setup puts a cfgcache entry into the context.
func Setup(ctx context.Context) context.Context {
	cachedCfg := cfgcache.Register(&cfgcache.Entry{
		Path: "config.cfg",
		Type: (*Config)(nil),
		Validator: func(ctx *validation.Context, msg proto.Message) error {
			validateConfig(ctx, msg.(*Config))
			return nil
		},
	})
	return context.WithValue(ctx, &clientCtxKey, cachedCfg)
}

// Get returns the config fetched using config client.
func Get(ctx context.Context) (*Config, error) {
	cachedCfg, err := getClient(ctx)
	if err != nil {
		return nil, err
	}
	cfg, err := cachedCfg.Get(ctx, nil)
	if err != nil {
		return nil, err
	}
	return cfg.(*Config), nil
}

// Update fetches the config from LUCI-config and puts it into the datastore.
func Update(ctx context.Context) error {
	cachedCfg, err := getClient(ctx)
	if err != nil {
		return err
	}
	_, err = cachedCfg.Update(ctx, nil)
	return err
}

// WithTestingContext transforms a given config string to a Config and put it
// in the testing context.
func WithTestingContext(ctx context.Context, cfgStr string) context.Context {
	var sampleCfg Config
	protov1.UnmarshalText(cfgStr, &sampleCfg)

	ctx = Setup(ctx)
	cachedCfg, _ := getClient(ctx)
	ctx = caching.WithEmptyProcessCache(ctx)
	ctx = cfgclient.Use(ctx, cfgmem.New(map[config.Set]cfgmem.Files{
		"services/${appid}": {
			cachedCfg.Path: sampleCfg.String(),
		},
	}))
	return ctx
}

// getClient returns the cfgcache entry saved in the context.
func getClient(ctx context.Context) (*cfgcache.Entry, error) {
	cachedCfg, _ := ctx.Value(&clientCtxKey).(*cfgcache.Entry)
	if cachedCfg == nil {
		return nil, errors.New("not a valid Config context, no cachedCfg available")
	}
	return cachedCfg, nil
}
