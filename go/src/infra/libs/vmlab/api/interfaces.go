// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"infra/libs/vmlab/internal/instance"
)

// TODO(b/250961857): Godoc for all interfaces and methods

type InstanceApi interface {
	Create(request CreateVmInstanceRequest) (VmInstance, error)
	Delete(VmInstance) error
	Cleanup(request CleanupVmInstancesRequest) error
}

func NewProvider(p Provider) (InstanceApi, error) {
	return instance.ProviderFactoryImpl{}.GetProvider(p)
}
