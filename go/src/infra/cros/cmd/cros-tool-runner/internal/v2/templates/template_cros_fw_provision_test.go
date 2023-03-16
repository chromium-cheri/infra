// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package templates

import (
	"errors"
	"testing"

	"go.chromium.org/chromiumos/config/go/test/api"
)

func getCrosProvisionTemplateRequest() *api.StartTemplatedContainerRequest {
	return &api.StartTemplatedContainerRequest{
		Name:           "my-container",
		ContainerImage: "gcr.io/image:123",
		Network:        network,
		Template: &api.Template{
		Container: &api.Template_CrosProvision{
		CrosProvision: &api.CrosFirmwareProvisionTemplate{}}}}
}
