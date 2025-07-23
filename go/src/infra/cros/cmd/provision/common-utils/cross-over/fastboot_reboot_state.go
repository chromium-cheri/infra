// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cross_over

import (
	"context"
	// "fmt"
	"log"

	"google.golang.org/protobuf/types/known/anypb"

	// storage_path "go.chromium.org/chromiumos/config/go"
	"go.chromium.org/chromiumos/config/go/test/api"

	// labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	commonutils "go.chromium.org/infra/cros/cmd/provision/common-utils"
)

// TODO: FastbootRebootState description
type FastbootRebootState struct {
	params *CrossOverParameters
}

func NewFastbootRebootState(params *CrossOverParameters) commonutils.ServiceState {
	return &FastbootRebootState{
		params: params,
	}
}

func (s FastbootRebootState) Execute(ctx context.Context, log *log.Logger) (*anypb.Any, api.InstallResponse_Status, error) {
	log.Println("Executing " + s.Name())

	// TODO: implement logic to reboot DUT in fastboot mode

	return nil, api.InstallResponse_STATUS_SUCCESS, nil
}

func (s FastbootRebootState) Next() commonutils.ServiceState {
	return NewFastbootImageState(s.params)
}

func (s FastbootRebootState) Name() string {
	return ""
}

func (s FastbootRebootState) Retry() bool {
	return false
}
