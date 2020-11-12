// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/config/server/cfgcache"
	"go.chromium.org/luci/config/validation"
	"google.golang.org/protobuf/proto"
)

var clientCtxKey = "infra/appengine/rubber-stamper/config.client"

// Setup puts a config client into the context.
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
	cachedCfg, _ := ctx.Value(&clientCtxKey).(*cfgcache.Entry)
	if cachedCfg == nil {
		return nil, errors.New("not a valid Config context, no cachedCfg available")
	}
	cfg, err := cachedCfg.Get(ctx, nil)
	if err != nil {
		return nil, err
	}
	return cfg.(*Config), nil
}

// Update fetches the config from LUCI-config and puts it into the datastore.
func Update(ctx context.Context) error {
	cachedCfg, _ := ctx.Value(&clientCtxKey).(*cfgcache.Entry)
	if cachedCfg == nil {
		return errors.New("not a valid Config context, no cachedCfg available")
	}
	_, err := cachedCfg.Update(ctx, nil)
	return err
}
