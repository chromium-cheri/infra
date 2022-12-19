// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package instance

import (
	"errors"

	"infra/libs/vmlab/api"
)

// ProviderFactory instantiates InstanceApi providers (implementations).
type ProviderFactory struct{}

// GetProvider returns an InstanceApi implementation based on ProviderId.
func (*ProviderFactory) GetProvider(providerId api.ProviderId) (api.InstanceApi, error) {
	// TODO(b/250961857): implement
	return nil, errors.New("unimplemented")
}
