// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package instance

import (
	"errors"

	"infra/libs/vmlab/api"
)

// ProviderFactory returns an InstanceApi implementation.
type ProviderFactory interface {
	GetProvider(api.Provider) (api.InstanceApi, error)
}

type ProviderFactoryImpl struct {
	ProviderFactory
}

func (*ProviderFactoryImpl) getProvider(provider api.Provider) (api.InstanceApi, error) {
	// TODO(b/250961857): implement provider factory
	return nil, errors.New("unimplemented")
}
