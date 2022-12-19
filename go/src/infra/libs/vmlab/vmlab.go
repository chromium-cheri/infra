// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vmlab

import (
	"infra/libs/vmlab/api"
	"infra/libs/vmlab/internal/instance"
)

// NewInstanceApi is a public constructor that wraps the internal
// ProviderFactory.
func NewInstanceApi(providerId api.ProviderId) (api.InstanceApi, error) {
	providerFactory := &instance.ProviderFactory{}
	return providerFactory.GetProvider(providerId)
}
