// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package external

import (
	"context"

	luciconfig "go.chromium.org/luci/config"

	"infra/cros/hwid"
	"infra/libs/git"
	"infra/libs/sheet"
	"infra/unifiedfleet/app/frontend/fake"

	"cloud.google.com/go/pubsub"
)

// WithTestingContext allows for mocked external interface.
func WithTestingContext(ctx context.Context) context.Context {
	_, err := GetServerInterface(ctx)
	if err != nil {
		es := &InterfaceFactory{
			cfgInterfaceFactory:           fakeCfgInterfaceFactory,
			crosInventoryInterfaceFactory: fakeCrosInventoryInterface,
			sheetInterfaceFactory:         fakeSheetInterfaceFactory,
			gitInterfaceFactory:           fakeGitInterfaceFactory,
			hwidInterfaceFactory:          fakeHwidInterfaceFactory,
		}
		ctx = context.WithValue(ctx, InterfaceFactoryKey, es)
		ctx = fakePubsubClientInterface(ctx)
		return ctx
	}
	return ctx
}

func fakePubsubClientInterface(ctx context.Context) context.Context {
	client, err := pubsub.NewClient(ctx, "testing-project")
	if err != nil {
		return nil
	}
	return context.WithValue(ctx, &pubsubKey, client)
}

func fakeCrosInventoryInterface(ctx context.Context, host string) (CrosInventoryClient, error) {
	return &fake.InventoryClient{}, nil
}

func fakeCfgInterfaceFactory(ctx context.Context) luciconfig.Interface {
	return &fake.LuciConfigClient{}
}

func fakeSheetInterfaceFactory(ctx context.Context) (sheet.ClientInterface, error) {
	return &fake.SheetClient{}, nil
}

func fakeGitInterfaceFactory(ctx context.Context, gitilesHost, project, branch string) (git.ClientInterface, error) {
	return &fake.GitClient{}, nil
}

func fakeHwidInterfaceFactory(ctx context.Context) (hwid.ClientInterface, error) {
	return &fake.HwidClient{}, nil
}
